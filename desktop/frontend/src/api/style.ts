const style = `
body {
  margin: 0;
  padding: 40px 56px;
  font-family: system-ui, sans-serif;
  font-size: 15px;
  line-height: 1.8;
  color: #27272a;
}

h1 {
  margin-top: 0;
  font-size: 32px;
}

h2 {
  margin-top: 36px;
  padding-bottom: 6px;
  border-bottom: 1px solid #e4e4e7;
}

h3 {
  margin-top: 24px;
}

pre {
  padding: 16px;
  overflow-x: auto;
  border-radius: 6px;
  background: #f4f4f5;
}

code {
  font-family: "Consolas", monospace;
  font-size: 13px;
}
`

// 读取全局文档样式。
export async function readStyle(): Promise<string> {
    return style
}