import { parser } from '@lezer/json'
import {
    highlightTree,
    tagHighlighter,
    tags,
} from '@lezer/highlight'

export interface HighlightToken {
    text: string
    className: string
}

// 定义语法类型与 CSS Class 的映射。
const highlighter = tagHighlighter([
    { tag: tags.propertyName, class: 'hl-property' },
    { tag: tags.string, class: 'hl-string' },
    { tag: tags.number, class: 'hl-number' },
    { tag: tags.bool, class: 'hl-literal' },
    { tag: tags.null, class: 'hl-literal' },
    { tag: tags.punctuation, class: 'hl-punctuation' },
])

// 将 JSON 文本转换为高亮片段。
export function highlightJson(code: string): HighlightToken[] {
    const tokens: HighlightToken[] = []

    const tree = parser.parse(code)

    let position = 0

    highlightTree(tree, highlighter, (from, to, classes) => {
        // 保留未高亮的内容，例如空格、缩进和换行。
        if (from > position) {
            tokens.push({
                text: code.slice(position, from),
                className: '',
            })
        }

        tokens.push({
            text: code.slice(from, to),
            className: classes,
        })

        position = to
    })

    // 保留最后剩余的内容。
    if (position < code.length) {
        tokens.push({
            text: code.slice(position),
            className: '',
        })
    }

    return tokens
}