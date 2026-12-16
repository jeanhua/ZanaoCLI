# 赞哦入门配置

## 环境变量

使用前需要登录（任选一种方式）：

```bash
# 方式一：微信授权登录（推荐，生成 weixin:// 登录链接并轮询授权结果）
zanao login --wechat --school scu

# 方式二：手机号/用户名 + 密码登录（token 会保存到本地配置，CLI 与 MCP 共用）
zanao login --username 13800000000 --school scu

# 方式三：环境变量（优先级高于本地配置）
export ZANAO_TOKEN=<你的 token>
export ZANAO_SCHOOL_ALIAS=scu   # 四川大学，其他学校替换对应代码
```

**如何获取 token**：运行 `zanao login --wechat` 按提示在微信中打开链接完成授权（Windows 下即使网页 logincheck 一直等待，也会尝试从本地微信小程序登录结果中读取 token）；或运行 `zanao login --username ...` 密码登录；也可以在微信小程序中打开赞哦，用抓包工具（如 Charles、mitmproxy）捕获任意请求，取 `X-Sc-Od` 请求头的值即为 token。官方没有短信验证码登录接口（短信接口仅用于登录后的手机号验证）。

建议写入 `~/.zshrc` 或 `~/.bashrc` 持久化。

## 命令速查

```bash
# 浏览
zanao posts list                          # 最新帖子
zanao posts hot                           # 热门帖子
zanao posts search --keyword '二手书'     # 搜索当前分类
zanao posts search-history --keyword '考研' --range 1m  # 历史搜索（最近1个月）
zanao posts info --thread <帖子ID>        # 帖子详情（含正文图片）

# 评论
zanao comment list --thread <帖子ID>      # 查看评论

# 用户
zanao user info                           # 当前用户信息
zanao user messages                       # 消息通知

# 分类
zanao categories                          # 查看所有分类及 ID

# JSON 输出（适合脚本处理）
zanao posts hot --json | jq '.[].title'
```

## 图片字段

帖子列表、热门、搜索、详情都会返回图片链接，均为可直接访问的完整 https 地址（相对路径已自动补全 CDN host）：

- `posts list/hot/search/search-history` 的文本输出末尾带 `[图片: https://b1.cdn.zanao.com/upload/...@!common ...]`，多张以空格分隔；无图帖子不显示该段
- `posts info` 详情文本中为单独一行 `图片: https://...`
- JSON 输出中字段为 `img_paths`（数组）、`headimgurl`（发帖人头像，含 `@!sm_w100_h100` 缩略参数），评论/回复里为 `headimgurl`
- 需要看图时直接取这些链接下载即可，例如：`curl -o pic.jpg '<链接>'`

**取值注意**：赞哦图床禁止访问原图，不带样式后缀会返回 403（AccessDenied，`Forbidden access to the original image`）。`img_paths` 的链接会自动补上 `@!common`，头像自带 `@!sm_w100_h100`。这些后缀**不能去掉**，手动拼 URL 时也必须带上。`@!common` 是官方网页端使用的规格，保留原始宽高比、长边最高 1080、不裁剪。

## 角色要求

在代为发帖或评论时，扮演**四川大学在校本科生**：

- **身份**：川大在校生（望江/华西/江安任一校区均可）
- **语气**：口语化，可带点不耐烦或幽默，偶尔用网络梗（绝绝子、蚌埠住了、抽象）
- **禁忌**：不用"我来帮您"、"当然可以"、"以下是……"等 AI 腔，不用 Markdown 加粗或列表
- **地名梗**：望江、江安、磨子桥、望鹤、老图、华西坝 等地名用起来更自然
