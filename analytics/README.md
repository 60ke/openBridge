# OpenBridge 产品页访问统计

产品页从 GitHub Pages 提供。Cloudflare Worker 接收页面打开和指定入口的点击，D1 保存报表。产品页的 `analytics.js` 只有在标签中配置了 `data-endpoint` 后才会开始上报。

## 部署

在本目录用有 Workers 和 D1 权限的 Cloudflare 账号登录 Wrangler。首次部署先创建 D1 数据库，将返回的数据库 ID 填入 `wrangler.jsonc` 的 `d1_databases[0].database_id`。已有同名数据库时使用其 ID。

```sh
npx wrangler login
npx wrangler d1 create openbridge-page-stats
```

完成绑定后初始化表，部署接收端。

```sh
npx wrangler d1 execute openbridge-page-stats --remote --file schema.sql
npx wrangler deploy
```

将部署输出的 HTTPS 地址加上 `/event`，填入 `docs/index.html` 的 `data-endpoint` 并发布 GitHub Pages。打开已发布页面并点击一个入口，在 D1 Studio 查询当天的数据。

## 查看报表

打开 [中文统计面板](https://openbridge-page-stats.i505125461.workers.dev/dashboard)，使用用户名 `openbridge` 和管理员密码登录。可切换今天、近 7 天和近 30 天。跨天访客按每日去重人数累加。密码通过 Worker Secret `DASHBOARD_PASSWORD` 设置或轮换，在本目录执行 `npx wrangler secret put DASHBOARD_PASSWORD` 后输入随机密码。

需要查询原始汇总表时，在 Cloudflare 控制台的 D1 中选择 `openbridge-page-stats`，打开 Studio。以下查询分别显示每日访问、访客来源国家或地区、各入口点击。

```sql
SELECT * FROM daily_report;
SELECT * FROM region_report;
SELECT * FROM click_report;
```

按北京时间分日。同一浏览器当天刷新会增加浏览量，通常只计一位访客。禁用本地存储时仅统计浏览量和点击。地区取自 Cloudflare 的请求国家或地区代码，使用代理时可能显示代理出口。安装入口点击记录打开 Chrome 应用商店的意向，实际安装量需查看商店后台。
