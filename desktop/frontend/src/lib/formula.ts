import { svgStyles, texToSVG } from './mathjax'

interface Formula {
    tex: string
    display: boolean
    target: HTMLElement
}

const ignored = [
    'pre',
    'code',
    '.nostem',
    '.nolatexmath',
    'mjx-container',
    'svg',
    'math',
    'script',
    'style',
    'textarea',
].join(', ')

// 收集文档中的块级公式和行内公式。
function collectFormulas(doc: Document): Formula[] {
    const formulas: Formula[] = []
    const content = doc.body

    if (!content) return formulas

    // 块级公式。
    for (const block of content.querySelectorAll<HTMLElement>(
        '.stemblock > .content'
    )) {
        if (block.closest(ignored)) continue

        const text = block.textContent.trim()

        if (text.startsWith('\\[') && text.endsWith('\\]')) {
            formulas.push({
                tex: text.slice(2, -2),
                display: true,
                target: block,
            })
        }
    }

    // 收集包含行内公式的文本节点。
    const walker = doc.createTreeWalker(
        content,
        NodeFilter.SHOW_TEXT
    )

    const texts: Text[] = []

    for (
        let node = walker.nextNode() as Text | null;
        node;
        node = walker.nextNode() as Text | null
    ) {
        if (
            node.data.includes('\\(') &&
            !node.parentElement?.closest(ignored + ', .stemblock')
        ) {
            texts.push(node)
        }
    }

    // 将行内公式拆分为独立节点，保留其他正文内容。
    for (const node of texts) {
        const fragment = doc.createDocumentFragment()

        let offset = 0

        for (const match of node.data.matchAll(/\\\(([\s\S]*?)\\\)/g)) {
            const index = match.index

            const target = doc.createElement('span')
            target.textContent = match[0]

            fragment.append(
                node.data.slice(offset, index),
                target,
            )

            formulas.push({
                tex: match[1]!,
                display: false,
                target,
            })

            offset = index + match[0].length
        }

        if (offset) {
            fragment.append(node.data.slice(offset))
            node.replaceWith(fragment)
        }
    }

    // 按文档中的实际顺序转换公式。
    return formulas.sort((a, b) =>
        a.target.compareDocumentPosition(b.target)
        & Node.DOCUMENT_POSITION_FOLLOWING
            ? -1
            : 1
    )
}

// 将文档中的 LaTeX 公式转换为 SVG。
// isCurrent 用于判断文档是否仍然有效，避免修改已经切换的笔记。
export async function renderFormulas(
    doc: Document,
    isCurrent: () => boolean,
): Promise<void> {
    try {
        if (!isCurrent()) return

        const formulas = collectFormulas(doc)

        if (!formulas.length) return

        // MathJax 样式需要单独注入 iframe。
        const style = doc.createElement('style')
        const css = await svgStyles()

        if (!isCurrent()) return

        style.textContent = css
        doc.head.append(style)

        for (const { tex, display, target } of formulas) {
            if (!isCurrent()) return

            try {
                const result = await texToSVG(tex, display)

                if (!isCurrent()) return
                if (!doc.body.contains(target)) continue

                // 将外层页面生成的 SVG 节点导入 iframe。
                const element = doc.importNode(result, true)

                if (display) {
                    target.replaceChildren(element)
                } else {
                    target.replaceWith(element)
                }
            } catch (error) {
                if (!isCurrent()) return

                console.error(
                    'Failed to convert formula:',
                    error,
                )
            }
        }

        // 公式转换期间，MathJax 可能补充新的样式规则。
        const finalCss = await svgStyles()

        if (isCurrent() && finalCss !== css) {
            style.textContent = finalCss
        }
    } catch (error) {
        if (isCurrent()) {
            console.error('Failed to render formulas:', error)
        }
    }
}