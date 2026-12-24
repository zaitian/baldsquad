package syncer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
)

type Issue struct {
	Severity string `json:"severity"` // error | warning
	Path     string `json:"path"`
	Message  string `json:"message"`
}

type SyncResult struct {
	Categories int      `json:"categories"`
	Courses    int      `json:"courses"`
	Chapters   int      `json:"chapters"`
	Quizzes    int      `json:"quizzes"`
	Errors     []string `json:"errors,omitempty"`
	Issues     []Issue  `json:"issues,omitempty"`
}

func (r *SyncResult) addIssue(severity, path, message string) {
	r.Issues = append(r.Issues, Issue{Severity: severity, Path: path, Message: message})
	if severity == "error" {
		r.Errors = append(r.Errors, fmt.Sprintf("%s: %s", path, message))
	}
}

var knownCodeLangs = map[string]bool{
	"js": true, "javascript": true, "ts": true, "typescript": true, "jsx": true, "tsx": true,
	"html": true, "css": true, "scss": true, "less": true, "vue": true, "svelte": true,
	"json": true, "jsonc": true, "yaml": true, "yml": true, "toml": true, "ini": true,
	"md": true, "markdown": true, "sql": true, "go": true, "golang": true,
	"python": true, "py": true, "java": true, "kotlin": true, "scala": true,
	"c": true, "cpp": true, "c++": true, "csharp": true, "cs": true, "php": true,
	"ruby": true, "rb": true, "swift": true, "rust": true, "rs": true, "dart": true,
	"bash": true, "sh": true, "shell": true, "zsh": true, "powershell": true, "ps1": true,
	"dockerfile": true, "docker": true, "makefile": true, "nginx": true, "xml": true, "lua": true,
	"http": true, "graphql": true, "diff": true, "text": true, "plaintext": true, "txt": true,
}

var runnableCodeLangs = map[string]bool{
	"js": true, "javascript": true, "py": true, "python": true, "go": true, "golang": true,
	"java": true, "c": true, "cpp": true, "c++": true, "php": true, "ruby": true, "rb": true,
}

// validateCodeBlocks reports fenced code blocks with unknown languages or unsupported run markers.
func validateCodeBlocks(content string) []string {
	var problems []string
	lines := strings.Split(content, "\n")
	fenceLen := 0
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		ticks := 0
		for ticks < len(trimmed) && trimmed[ticks] == '`' {
			ticks++
		}
		if ticks < 3 {
			continue
		}
		rest := strings.TrimSpace(trimmed[ticks:])
		if fenceLen > 0 {
			if ticks >= fenceLen && rest == "" {
				fenceLen = 0
			}
			continue
		}
		fenceLen = ticks
		if rest == "" {
			continue
		}
		parts := strings.Fields(rest)
		lang := strings.ToLower(parts[0])
		if !knownCodeLangs[lang] {
			problems = append(problems, fmt.Sprintf("第 %d 行代码块语言 %q 无法识别", i+1, parts[0]))
		}
		for _, flag := range parts[1:] {
			if strings.EqualFold(flag, "run") && !runnableCodeLangs[lang] {
				problems = append(problems, fmt.Sprintf("第 %d 行代码块标记了 run，但暂不支持在线运行 %q", i+1, parts[0]))
			}
		}
	}
	return problems
}

func validateQuizMeta(q QuizMeta) string {
	if strings.TrimSpace(q.Question) == "" {
		return "题干不能为空"
	}
	if len(q.Options) < 2 {
		return "至少需要 2 个选项"
	}
	for _, opt := range q.Options {
		if strings.TrimSpace(opt) == "" {
			return "选项内容不能为空"
		}
	}
	if q.Answer < 0 || q.Answer >= len(q.Options) {
		return fmt.Sprintf("正确选项索引 %d 超出范围（共 %d 个选项）", q.Answer, len(q.Options))
	}
	return ""
}

type CategoryMeta struct {
	Name        string `yaml:"name"`
	Icon        string `yaml:"icon"`
	Description string `yaml:"description"`
	Sort        int    `yaml:"sort"`
}

type CourseMeta struct {
	Title   string   `yaml:"title"`
	Summary string   `yaml:"summary"`
	Cover   string   `yaml:"cover"`
	Level   string   `yaml:"level"`
	Tags    []string `yaml:"tags"`
	Sort    int      `yaml:"sort"`
}

type QuizMeta struct {
	Question    string   `yaml:"question"`
	Options     []string `yaml:"options"`
	Answer      int      `yaml:"answer"`
	Explanation string   `yaml:"explanation"`
}

type ChapterMeta struct {
	Title   string     `yaml:"title"`
	Summary string     `yaml:"summary"`
	Order   int        `yaml:"order"`
	Quiz    []QuizMeta `yaml:"quiz"`
}

var (
	orderPrefix = regexp.MustCompile(`^(\d+)[-_]?`)
	nonSlug     = regexp.MustCompile(`[^a-z0-9]+`)
)

func SplitFrontmatter(raw string) (string, string) {
	text := strings.ReplaceAll(raw, "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return "", text
	}
	rest := text[4:]
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return "", text
	}
	fm := rest[:idx]
	body := rest[idx+4:]
	body = strings.TrimPrefix(body, "\n")
	return fm, strings.TrimSpace(body) + "\n"
}

func parseYAML[T any](data string) (T, error) {
	var out T
	if strings.TrimSpace(data) == "" {
		return out, nil
	}
	err := yaml.Unmarshal([]byte(data), &out)
	return out, err
}

func readMeta[T any](path string) (T, error) {
	var out T
	data, err := os.ReadFile(path)
	if err != nil {
		return out, err
	}
	fm, _ := SplitFrontmatter(string(data))
	if fm != "" {
		return parseYAML[T](fm)
	}
	return parseYAML[T](string(data))
}

func chapterSlug(filename string) string {
	name := strings.TrimSuffix(filename, filepath.Ext(filename))
	if m := orderPrefix.FindStringSubmatch(name); len(m) == 2 {
		name = name[len(m[0]):]
	}
	slug := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if slug == "" {
		slug = "chapter"
	}
	return slug
}

func chapterOrder(filename string, meta ChapterMeta, fallback int) int {
	if meta.Order > 0 {
		return meta.Order
	}
	if m := orderPrefix.FindStringSubmatch(filepath.Base(filename)); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil {
			return n
		}
	}
	return fallback
}

func upsertCategory(db *gorm.DB, slug string, meta CategoryMeta) (*models.Category, error) {
	var cat models.Category
	err := db.Where("slug = ?", slug).First(&cat).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	if err == gorm.ErrRecordNotFound {
		cat = models.Category{Slug: slug, Name: meta.Name, Icon: meta.Icon, Description: meta.Description, Sort: meta.Sort}
		if cat.Name == "" {
			cat.Name = slug
		}
		return &cat, db.Create(&cat).Error
	}
	updates := map[string]any{
		"name":        firstNonEmpty(meta.Name, cat.Name),
		"icon":        firstNonEmpty(meta.Icon, cat.Icon),
		"description": firstNonEmpty(meta.Description, cat.Description),
	}
	if meta.Sort != 0 {
		updates["sort"] = meta.Sort
	}
	if err := db.Model(&cat).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &cat, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// Sync scans the content directory and upserts categories, courses, chapters and quizzes.
func Sync(db *gorm.DB, contentDir string) (*SyncResult, error) {
	res := &SyncResult{}
	entries, err := os.ReadDir(contentDir)
	if err != nil {
		return res, fmt.Errorf("读取内容目录失败: %w", err)
	}
	seenCourses := map[string]string{}
	for _, catEntry := range entries {
		if !catEntry.IsDir() || strings.HasPrefix(catEntry.Name(), ".") {
			continue
		}
		catDir := filepath.Join(contentDir, catEntry.Name())
		var catMeta CategoryMeta
		categoryFile := filepath.Join(catDir, "category.yaml")
		if _, statErr := os.Stat(categoryFile); statErr == nil {
			catMeta, err = readMeta[CategoryMeta](categoryFile)
			if err != nil {
				res.addIssue("error", catEntry.Name()+"/category.yaml", "解析失败: "+err.Error())
				continue
			}
		} else {
			res.addIssue("warning", catEntry.Name()+"/category.yaml", "缺少 category.yaml，将使用目录名作为分类名称")
		}
		if strings.TrimSpace(catMeta.Name) == "" {
			res.addIssue("error", catEntry.Name()+"/category.yaml", "frontmatter 缺少必填字段 name")
			continue
		}
		cat, err := upsertCategory(db, catEntry.Name(), catMeta)
		if err != nil {
			res.addIssue("error", catEntry.Name(), err.Error())
			continue
		}
		res.Categories++

		courseEntries, err := os.ReadDir(catDir)
		if err != nil {
			res.addIssue("error", catEntry.Name(), err.Error())
			continue
		}
		for _, courseEntry := range courseEntries {
			if !courseEntry.IsDir() || strings.HasPrefix(courseEntry.Name(), ".") {
				continue
			}
			courseRel := catEntry.Name() + "/" + courseEntry.Name()
			courseDir := filepath.Join(catDir, courseEntry.Name())
			if prev, exists := seenCourses[courseEntry.Name()]; exists {
				res.addIssue("error", courseRel, fmt.Sprintf("课程 slug 重复（已被 %s 使用）", prev))
				continue
			}
			var courseMeta CourseMeta
			courseFile := filepath.Join(courseDir, "course.yaml")
			if _, statErr := os.Stat(courseFile); statErr == nil {
				courseMeta, err = readMeta[CourseMeta](courseFile)
				if err != nil {
					res.addIssue("error", courseRel+"/course.yaml", "解析失败: "+err.Error())
					continue
				}
			} else {
				res.addIssue("error", courseRel+"/course.yaml", "缺少 course.yaml")
				continue
			}
			if strings.TrimSpace(courseMeta.Title) == "" {
				res.addIssue("error", courseRel+"/course.yaml", "frontmatter 缺少必填字段 title")
				continue
			}
			seenCourses[courseEntry.Name()] = courseRel
			course, cErr := upsertCourse(db, cat.ID, courseEntry.Name(), courseMeta)
			if cErr != nil {
				res.addIssue("error", courseRel, cErr.Error())
				continue
			}
			res.Courses++
			c, q, sErr := syncChapters(db, course.ID, courseDir, courseRel, res)
			if sErr != nil {
				res.addIssue("error", courseRel, sErr.Error())
			}
			res.Chapters += c
			res.Quizzes += q
		}
	}
	return res, nil
}

func upsertCourse(db *gorm.DB, categoryID uint, slug string, meta CourseMeta) (*models.Course, error) {
	var course models.Course
	err := db.Where("slug = ?", slug).First(&course).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	tags := strings.Join(meta.Tags, ",")
	if err == gorm.ErrRecordNotFound {
		course = models.Course{
			CategoryID: categoryID,
			Slug:       slug,
			Title:      firstNonEmpty(meta.Title, slug),
			Summary:    meta.Summary,
			Cover:      meta.Cover,
			Level:      firstNonEmpty(meta.Level, "beginner"),
			Tags:       tags,
			Sort:       meta.Sort,
			Status:     "published",
		}
		return &course, db.Create(&course).Error
	}
	updates := map[string]any{
		"category_id": categoryID,
		"title":       firstNonEmpty(meta.Title, course.Title),
		"summary":     firstNonEmpty(meta.Summary, course.Summary),
		"cover":       firstNonEmpty(meta.Cover, course.Cover),
		"level":       firstNonEmpty(meta.Level, course.Level),
		"tags":        firstNonEmpty(tags, course.Tags),
	}
	if meta.Sort != 0 {
		updates["sort"] = meta.Sort
	}
	if err := db.Model(&course).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &course, nil
}

func syncChapters(db *gorm.DB, courseID uint, courseDir, relPrefix string, res *SyncResult) (int, int, error) {
	entries, err := os.ReadDir(courseDir)
	if err != nil {
		return 0, 0, err
	}
	type chapterFile struct {
		path string
		name string
	}
	var files []chapterFile
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		files = append(files, chapterFile{path: filepath.Join(courseDir, e.Name()), name: e.Name()})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })

	chapterCount, quizCount := 0, 0
	seen := map[string]bool{}
	for idx, f := range files {
		relPath := relPrefix + "/" + f.name
		raw, readErr := os.ReadFile(f.path)
		if readErr != nil {
			res.addIssue("error", relPath, "读取文件失败: "+readErr.Error())
			continue
		}
		fm, body := SplitFrontmatter(string(raw))
		meta, parseErr := parseYAML[ChapterMeta](fm)
		if parseErr != nil {
			res.addIssue("error", relPath, "frontmatter 解析失败: "+parseErr.Error())
			continue
		}
		if strings.TrimSpace(meta.Title) == "" {
			res.addIssue("error", relPath, "frontmatter 缺少必填字段 title")
			continue
		}
		slug := chapterSlug(f.name)
		if seen[slug] {
			res.addIssue("error", relPath, fmt.Sprintf("章节 slug %q 在本课程内重复", slug))
			continue
		}
		seen[slug] = true
		sortNo := chapterOrder(f.name, meta, idx+1)

		for _, problem := range validateCodeBlocks(body) {
			res.addIssue("warning", relPath, problem)
		}

		var chapter models.Chapter
		err := db.Where("course_id = ? AND slug = ?", courseID, slug).First(&chapter).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return chapterCount, quizCount, err
		}
		if err == gorm.ErrRecordNotFound {
			chapter = models.Chapter{
				CourseID:   courseID,
				Title:      meta.Title,
				Slug:       slug,
				Summary:    meta.Summary,
				Content:    body,
				Sort:       sortNo,
				Status:     "published",
				SourcePath: relPath,
			}
			if err := db.Create(&chapter).Error; err != nil {
				return chapterCount, quizCount, err
			}
		} else {
			if err := db.Model(&chapter).Updates(map[string]any{
				"title":       meta.Title,
				"summary":     firstNonEmpty(meta.Summary, chapter.Summary),
				"content":     body,
				"sort":        sortNo,
				"source_path": relPath,
			}).Error; err != nil {
				return chapterCount, quizCount, err
			}
		}
		chapterCount++

		if err := db.Where("chapter_id = ?", chapter.ID).Delete(&models.Quiz{}).Error; err != nil {
			return chapterCount, quizCount, err
		}
		for qIdx, q := range meta.Quiz {
			if msg := validateQuizMeta(q); msg != "" {
				res.addIssue("error", relPath, fmt.Sprintf("第 %d 道题目不合法: %s", qIdx+1, msg))
				continue
			}
			options, _ := json.Marshal(q.Options)
			quiz := models.Quiz{
				ChapterID:   chapter.ID,
				Question:    strings.TrimSpace(q.Question),
				OptionsJSON: string(options),
				Answer:      q.Answer,
				Explanation: strings.TrimSpace(q.Explanation),
				Sort:        qIdx + 1,
			}
			if err := db.Create(&quiz).Error; err == nil {
				quizCount++
			}
		}
	}

	// Remove chapters that came from files which no longer exist.
	var synced []models.Chapter
	if err := db.Where("course_id = ? AND source_path <> ''", courseID).Find(&synced).Error; err == nil {
		for _, ch := range synced {
			if !seen[ch.Slug] && strings.HasPrefix(ch.SourcePath, relPrefix+"/") {
				_ = db.Where("chapter_id = ?", ch.ID).Delete(&models.Quiz{}).Error
				_ = db.Delete(&ch).Error
			}
		}
	}
	return chapterCount, quizCount, nil
}
