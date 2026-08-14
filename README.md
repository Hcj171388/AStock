# AStock Web 金融客户端

AStock 是一个使用 Go、HTML、CSS 和原生响应式 JavaScript 构建的轻量金融行情客户端。后端负责静态资源托管与行情接口代理，前端提供自选股查询、行情卡片和移动端适配界面。

## 功能

- Go `net/http` 服务，无第三方依赖。
- `/api/quotes` 行情接口，支持逗号、空格或分号分隔的股票代码。
- 可通过环境变量对接真实行情服务；未配置时自动使用演示数据。
- 响应式卡片布局，适配桌面、平板和手机。

## 运行

```bash
go run .
```

浏览器打开 <http://localhost:8080>。

## 配置

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `ADDR` | `:8080` | HTTP 监听地址 |
| `FT_MARKET_API_BASE` | 空 | 行情服务基础地址，服务会请求 `${FT_MARKET_API_BASE}/quotes?symbols=AAPL,MSFT` |
| `FT_MARKET_API_TOKEN` | 空 | 可选 Bearer Token |
| `DEMO_MODE` | `true` | 设为 `false` 且配置 `FT_MARKET_API_BASE` 后启用真实接口 |

> 注：当前环境无法直接读取开发文档链接内容，因此接口路径按常见金融行情网关形态封装为可配置代理；如文档约定不同，只需调整 `FT_MARKET_API_BASE` 或 `fetchQuotes` 的请求映射。
