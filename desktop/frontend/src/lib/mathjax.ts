type MathJaxRuntime = {
    startup: {
        promise: Promise<void>
        adaptor: { cssText(style: HTMLStyleElement): string }
    }
    tex2svgPromise(tex: string, options: { display: boolean }): Promise<HTMLElement>
    svgStylesheet(): HTMLStyleElement
}

declare global {
    interface Window {
        MathJax?: MathJaxRuntime | {
            startup: { typeset: boolean }
            svg: { fontCache: 'local' }
            tex: { packages: { '[-]': string[] } }
            options: { renderActions: { attachSpeech: [] } }
        }
    }
}

let ready: Promise<MathJaxRuntime> | undefined

function initializeMathJax() {
    return ready ??= (async () => {
        window.MathJax = {
            startup: { typeset: false },
            svg: { fontCache: 'local' },
            // 让未知命令和语法错误走原文回退路径。
            tex: { packages: { '[-]': ['noundefined', 'noerrors'] } },
            // 静态 SVG 转换不等待需要额外资源的语音/盲文 worker。
            options: { renderActions: { attachSpeech: [] } },
        }
        await import('mathjax/tex-svg.js')
        // The bundle replaces the startup config with its browser runtime.
        const runtime = window.MathJax as unknown as MathJaxRuntime
        await runtime.startup.promise
        return runtime
    })()
}

export async function texToSVG(tex: string, display: boolean) {
    const runtime = await initializeMathJax()
    const container = await runtime.tex2svgPromise(tex, { display })
    // TeX 错误也可能以正常 resolve 的 merror 输出返回。
    const error = container.querySelector('[data-mjx-error], [data-mml-node="merror"]')
    if (error || !container.querySelector('svg')) {
        throw new Error(error?.getAttribute('data-mjx-error') || 'Invalid TeX or missing SVG')
    }
    return container
}

export async function svgStyles() {
    const runtime = await initializeMathJax()
    const style = runtime.svgStylesheet()
    // browser adaptor 通过 CSSOM 读取动态规则，样式节点需要已挂载。
    if (!style.isConnected) document.head.append(style)
    return runtime.startup.adaptor.cssText(style)
}
