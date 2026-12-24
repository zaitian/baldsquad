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

type SyncResult struct {
	Categories int      `json:"categories"`
	Courses    int      `json:"courses"`
	Chapters   int      `json:"chapters"`
	Quizzes    int      `json:"quizzes"`
	Errors     []string `json:"errors,omitempty"`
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
	for _, catEntry := range entries {
		if !catEntry.IsDir() || strings.HasPrefix(catEntry.Name(), ".") {
			continue
		}
		catDir := filepath.Join(contentDir, catEntry.Name())
		var catMeta CategoryMeta
		if _, statErr := os.Stat(filepath.Join(catDir, "category.yaml")); statErr == nil {
			catMeta, err = readMeta[CategoryMeta](filepath.Join(catDir, "category.yaml"))
			if err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("%s/category.yaml: %v", catEntry.Name(), err))
				continue
			}
		}
		cat, err := upsertCategory(db, catEntry.Name(), catMeta)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: %v", catEntry.Name(), err))
			continue
		}
		res.Categories++

		courseEntries, err := os.ReadDir(catDir)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: %v", catEntry.Name(), err))
			continue
		}
		for _, courseEntry := range courseEntries {
			if !courseEntry.IsDir() || strings.HasPrefix(courseEntry.Name(), ".") {
				continue
			}
			courseDir := filepath.Join(catDir, courseEntry.Name())
			var courseMeta CourseMeta
			if _, statErr := os.Stat(filepath.Join(courseDir, "course.yaml")); statErr == nil {
				courseMeta, err = readMeta[CourseMeta](filepath.Join(courseDir, "course.yaml"))
				if err != nil {
					res.Errors = append(res.Errors, fmt.Sprintf("%s/%s/course.yaml: %v", catEntry.Name(), courseEntry.Name(), err))
					continue
				}
			}
			course, cErr := upsertCourse(db, cat.ID, courseEntry.Name(), courseMeta)
			if cErr != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("%s/%s: %v", catEntry.Name(), courseEntry.Name(), cErr))
				continue
			}
			res.Courses++
			c, q, sErr := syncChapters(db, course.ID, courseDir, catEntry.Name()+"/"+courseEntry.Name())
			if sErr != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("%s/%s: %v", catEntry.Name(), courseEntry.Name(), sErr))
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

func syncChapters(db *gorm.DB, courseID uint, courseDir, relPrefix string) (int, int, error) {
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
		raw, readErr := os.ReadFile(f.path)
		if readErr != nil {
			continue
		}
		fm, body := SplitFrontmatter(string(raw))
		meta, _ := parseYAML[ChapterMeta](fm)
		slug := chapterSlug(f.name)
		seen[slug] = true
		sortNo := chapterOrder(f.name, meta, idx+1)
		relPath := relPrefix + "/" + f.name

		var chapter models.Chapter
		err := db.Where("course_id = ? AND slug = ?", courseID, slug).First(&chapter).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return chapterCount, quizCount, err
		}
		if err == gorm.ErrRecordNotFound {
			chapter = models.Chapter{
				CourseID:   courseID,
				Title:      firstNonEmpty(meta.Title, slug),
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
				"title":       firstNonEmpty(meta.Title, chapter.Title),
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
			options, _ := json.Marshal(q.Options)
			quiz := models.Quiz{
				ChapterID:   chapter.ID,
				Question:    q.Question,
				OptionsJSON: string(options),
				Answer:      q.Answer,
				Explanation: q.Explanation,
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
