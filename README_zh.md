<p align="center"><a href="https://chatwiki.com/"><img src="./imgs/zh/banner.png" alt="ChatWiki AI-Agent 客服平台"></a></p>

<p align="center">
  <a href="./README.md">English</a> |
  <a href="./README_zh.md">简体中文</a> |
  <a href="./UpdateLog.md">更新日志</a> |
  <a href="https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/ykeoauc4g9k2dwv1">帮助文档</a>
</p>

## 🎯 产品定位

ChatWiki AI-Agent 客服平台全面接入微信生态开放能力，支持小红书私信、快手视频号等渠道，以及 Messenger、Telegram、LINE、WhatsApp
等海外主流社交平台。平台集成私信留言自动回复、知识库精准问答、AI 辅助坐席、人机协同转人工等客服能力，让 AI
承接重复咨询，由人工跟进复杂问题，帮助客服团队降本增效、全天候在线服务。

![ChatWiki 产品定位](./imgs/zh/product-positioning.png)

## ✨ 核心特性

### 💬 全渠道接入

- **全行业首创**：未认证公众号私信自动回复，支持文本、语音、图片、小程序卡片、视频消息等。

- **国内渠道：** 覆盖微信公众号（私信与留言）、微信小程序、微信客服、企微机器人、飞书机器人、钉钉机器人，以及网站嵌入窗口、WebApp
  与通过 API Key 接入的自有业务系统，国内咨询统一接待。

- **国外渠道：** 支持 Messenger、Telegram、LINE、WhatsApp 等海外主流社交平台，海外询盘汇聚同一后台，跨时区自动应答。

![全渠道接入](./imgs/zh/omnichannel.png)

### 🤖 AI 客服应答能力

- **文档知识库：** 支持 URL 读取、文档批量导入、API 对接，支持 AI 分段、QA 分段、父子分段，并提供向量、全文和混合检索，让机器人基于企业资料准确应答。

- **问答知识库：** 上传文档自动抽取问答知识，支持未知问题自动聚类，支持从人工对话中总结常用 FAQ，持续沉淀客服话术。

- **精细化配置：** 支持自定义系统提示词、欢迎语与未知问题提示语，并可配置智能菜单，客服话术与引导策略可按业务场景精细调整。

![AI 客服应答能力](./imgs/zh/ai-customer-service.png)

### 🤖 Agent 智能客服模式

面向多轮、复杂咨询场景，Agent 可基于人设与知识库理解上下文、拆解任务，并调用工具完成多步应答和业务处理。

- **自主理解与规划：** 结合人设设定与知识库，理解多轮对话上下文，自动拆解用户问题并规划处理步骤。

- **Skill 灵活扩展：** 通过 Skill 菜单为 Agent 装配工作流、插件、MCP 工具、内置工具等多种能力，按客服场景灵活扩展机器人的业务处理能力。

- **工具调用与流程执行：** 支持调用工作流与双向 MCP 服务完成信息查询、业务处理等多步任务，让客服机器人直接衔接现有业务流程。

![Agent 智能客服模式](./imgs/zh/agent-customer-service.png)

### 🙋 人机协同与客服工作台

- **转人工客服：** 机器人处理常见咨询，人工客服可介入处理复杂问题，支持多客服协同分配。

- **会话记录与反馈：** 完整留存会话记录，支持查看问答反馈及机器人回复的点赞点踩，服务过程可追溯。

- **统计分析：** 支持按日期筛选统计数据并导出，便于量化评估机器人服务效果。

![人机协同与客服工作台](./imgs/zh/human-agent-collaboration.png)

### ⚙️ 基础能力与系统集成

- **模型支持：** 支持 DeepSeek、Doubao Pro、Qwen Max、OpenAI、Claude 等全球 20 多种主流模型。

- **工作流编排：** 支持对话工作流和定时工作流，包含基础工作流节点、双向 MCP、Agent 模式和用户交互，可灵活搭建咨询分流、自动应答等客服流程。

- **多账号权限管理：** 管理、编辑、查看三级权限体系，实现数据权限隔离。支持 IP 白名单，登录日志永久留存。

![基础能力与系统集成](./imgs/zh/system-integration.png)

## 🛸UI

- 🌍 **免费体验网址**： [chatwiki.com](https://chatwiki.com/)

## 🚀 一键部署

ChatWiki 社区版基于 Docker 部署，只需简单几步即可完成安装：

```
# 安装 Docker
sudo curl -sSL https://get.docker.com/ | CHANNEL=stable sh
# 克隆项目
git clone https://github.com/zhimaAi/chatwiki.git
cd chatwiki/docker
# 启动服务
docker compose up -d
# 开始使用，通过IP+端口访问(需要开放指定的端口${CHAT_SERVICE_PORT},默认18080)
# 默认账号：admin
# 默认密码：chatwiki.com@123
```

在安装和部署中有任何问题或者建议，可以 [联系我们](https://github.com/zhimaAi/chatwiki?tab=readme-ov-file#contact-us)
或者查看 [帮助文档](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1?source=aHR0cHM6Ly9jaGF0d2lraS5jb20v)
获取帮助，也可以参考下面的文档。

- [通过chatwiki安装助手安装](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/tvwn5npk63aqikq1)

- [一键部署ChatWiki社区版](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/wql8ekkylbwegbzo)

- [docker镜像站安装+离线安装](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/aa3htgexhdocyagr)

- [免Docker部署ChatWiki](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/klriercbhpy97o0g)

- [宝塔Linux面板部署ChatWiki社区版](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/gefgwdfnclua7d9y)

- [使用1Panel部署ChatWiki社区版](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/munvto5g1ctc1gcu)

- [如何配置模型供应商及支持的模型](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/pn79lkvl53bo0xxm)

- [本地模型部署](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/evmy0rr9gr2gp2i0)

- [如何配置对外服务和接收推送的域名](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/nfk4slc95s4i8u4v)

- [如何获取大模型ApiKey](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/lx3ho90skq95dpdq)

## 💻 技术栈

----

- 前端：vue.js

- 后端：golang +python

- 数据库：PostgreSQL16+pgvector+zhparser

<h2>🏡社区交流&联系我们 <a name="contact-us"></a></h2>

----
欢迎联系我们获取帮助，或者提供建议帮助我们改善ChatWiki。您可以通过以下方式联系我们：

- **帮助：** 查看 [帮助文档](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1?source=aHR0cHM6Ly9jaGF0d2lraS5jb20v)
- **邮箱：** 您可以发送邮件到 [jarvis@2bai.com.cn](mailto:jarvis@2bai.com.cn)联系我们。
- **微信：** 使用微信扫码加入ChatWiki技术交流群，添加请备注“chatwiki”

<p align="left"><img src="./imgs/contact-us.png" alt="contact-us"></p>

## 📖 **更新日志**

---
查看完整更新日志请点击👉️👉️[UpdateLog.md](./UpdateLog.md)

**2026/12/31**

1.新增点踩标签，用户可在点踩时选择标签快速反馈<br/>
2.新版界面中的机器人功能中心改用选项卡和卡片展示各项功能<br/>
3.Agent 内置工具在调用时校验参数类型，类型不匹配时返回错误信息，避免中断回答<br/>
4.【STD】续费旗舰版时不再弹出企业版续费窗口<br/>

**2026/12/25**

1.【STD】优化 AI 推荐回复，检索时仅从问答知识库召回内容<br/>
2.【安全加固】移除 Web2Skill 和 Doc2Skill 的自定义提示词。创建和更新任务时会忽略 `custom_prompt`，任务列表和详情不再返回该字段。已有数据保留，调用方请停止读写该字段<br/>
3.【安全加固】防止通过自定义域名注入 Nginx 配置或访问指定目录以外的文件<br/>
4.【安全加固】新增或编辑自定义域名时提前拦截无效域名<br/>
5.【安全加固】排查并修复 SQL 注入漏洞<br/>
6.Web2Skill 支持定时自动更新<br/>
7.机器人新增版本发布记录，支持版本比对<br/>
8.【STD】旗舰版到期后，系统会提示自定义模型功能将在 14 天后关闭<br/>
9.数据表中已有字段的 key 和类型不可修改。升级时会按字段类型转换历史数据，无法转换的值会先备份到 `form_entry_type_backup_202612160930`，再从对应记录中移除。请在升级前备份数据库。导入 `.csl` 文件时，若字段值无法转换，导入会中止，请修正数据后重试<br/>

**2026/12/18**

1.限流设置新增按 IP 限流功能<br/>
2.优化新版界面中机器人选择列表右侧的类型标识样式<br/>
3.移除聊天机器人直接管理数据表的功能。导入旧版 `.csl` 文件时，不再恢复聊天机器人与数据表的直接关联。如需操作数据表，可在关联的工作流中使用数据表节点<br/>
4.新版界面下，Agent 新增商品库选项卡和快捷入口<br/>

## 协议

---

本项目遵循[ChatWiki Open Source License](https://github.com/zhimaAi/chatwiki/blob/main/LICENSE)
开源协议。[ChatWiki Open Source License](https://github.com/zhimaAi/chatwiki/blob/main/LICENSE)基于Apache License
2.0协议，但是有一些额外的限制：

1. ChatWiki 对个人用户免费，包括个人从事的非商业或商业活动。
2. 任何公司、组织、机构或团队若将 ChatWiki 用于商业目的，均须联系我们获得商业授权。
3. 在使用 ChatWiki 的前端组件时，您不得移除或修改其中包含的“ChatWiki”标识、商标或版权声明。

**完整的许可证文本请查看：[LICENSE](./LICENSE) 文件，需要获取商业授权请[联系我们](#contact-us)**

