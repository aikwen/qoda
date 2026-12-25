const documents: Record<string, string> = {
    'dev/toolkit.adoc': `
    <h1>Toolkit</h1>

    <h2 id="terminal">Terminal</h2>
    <h3>Rio</h3>
    <p>GPU-accelerated terminal emulator.</p>

    <h2 id="development">Development</h2>
    <h3>Codex CLI</h3>
    <p>AI coding agent in the terminal.</p>

    <h2 id="environment">Environment</h2>
    <h3>Miniconda</h3>
    <p>Lightweight environment management.</p>
  `,

    'go/context.adoc': `
    <h1>Go Context</h1>

    <h2 id="introduction">Introduction</h2>
    <p>Context 用于管理请求的生命周期。</p>

    <h2 id="cancel">Cancellation</h2>
    <pre><code>ctx, cancel := context.WithCancel(ctx)
defer cancel()</code></pre>

    <h2 id="deadline">Deadline</h2>
    <p>Context 支持截止时间和超时控制。</p>
  `,
}

// 渲染指定文档，force 为 true 时跳过缓存。
export async function render(
    path: string,
    _force = false,
): Promise<string> {
    if (documents[path]) {
        return documents[path]
    }

    const name = path.split('/').pop()?.replace(/\.adoc$/, '') ?? ''

    const title = name
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')

    return `
    <h1>${title}</h1>

    <h2>Introduction</h2>
    <p>Mock document content.</p>

    <h2>Example</h2>
    <pre><code>Hello Qoda</code></pre>
  `
}