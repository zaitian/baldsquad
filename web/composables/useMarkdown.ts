import MarkdownIt from 'markdown-it'
import hljs from 'highlight.js'

export interface TocItem {
  id: string
  text: string
  level: number
}

let mdInstance: MarkdownIt | null = null
let headingCounter = 0
let codeLabels = { run: '▶ 运行', copy: '复制' }

function getMd() {
  if (mdInstance) return mdInstance
  const md = new MarkdownIt({ html: false, linkify: true, breaks: false })

  md.renderer.rules.heading_open = (tokens, idx, _options, env) => {
    const token = tokens[idx]!
    const level = Number(token.tag.slice(1))
    const inline = tokens[idx + 1]
    const text = inline && inline.type === 'inline' ? inline.content.replace(/`/g, '').trim() : ''
    headingCounter += 1
    const id = `sec-${headingCounter}`
    token.attrSet('id', id)
    const toc = (env as any).toc as TocItem[] | undefined
    if (toc && (level === 2 || level === 3)) {
      toc.push({ id, text, level })
    }
    return `<h${level} id="${id}">`
  }

  md.renderer.rules.fence = (tokens, idx) => {
    const token = tokens[idx]!
    const info = token.info ? md.utils.unescapeAll(token.info).trim() : ''
    const parts = info ? info.split(/\s+/) : []
    const lang = parts[0] || 'text'
    const runnable = parts.includes('run')
    const code = token.content
    const highlighted = hljs.getLanguage(lang)
      ? hljs.highlight(code, { language: lang, ignoreIllegals: true }).value
      : md.utils.escapeHtml(code)
    const runBtn = runnable
      ? `<button type="button" class="code-btn code-btn-run" data-action="run">${codeLabels.run}</button>`
      : ''
    return `<div class="code-block" data-lang="${lang}" data-run="${runnable ? '1' : '0'}">
  <div class="code-head"><span class="code-lang">${lang}</span><span class="code-actions">${runBtn}<button type="button" class="code-btn" data-action="copy">${codeLabels.copy}</button></span></div>
  <pre><code class="hljs language-${lang}">${highlighted}</code></pre>
  <pre class="code-output" hidden></pre>
</div>`
  }

  mdInstance = md
  return md
}

export function useMarkdown() {
  const { locale } = useLocale()

  function render(source: string) {
    const md = getMd()
    codeLabels = locale.value === 'en'
      ? { run: '▶ Run', copy: 'Copy' }
      : { run: '▶ 运行', copy: '复制' }
    const env: { toc: TocItem[] } = { toc: [] }
    const html = md.render(source || '', env)
    return { html, toc: env.toc }
  }
  return { render }
}
