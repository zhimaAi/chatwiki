<p align="center"><a href="https://chatwiki.com/"><img src="./imgs/en/banner.png" alt="ChatWiki AI agent platform for customer support"></a></p>

<p align="center">
  <a href="./README.md">English</a> |
  <a href="./README_zh.md">简体中文</a> |
  <a href="./UpdateLog.md">Changelog</a> |
  <a href="https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/ykeoauc4g9k2dwv1">Help Documentation</a>
</p>

## 🎯 Product Positioning

ChatWiki is an AI agent platform for customer support. It integrates with the WeChat ecosystem, including WeChat
Channels, and supports Xiaohongshu direct messages, Kuaishou, Messenger, Telegram, LINE, and WhatsApp. It provides
automatic replies to messages and comments, knowledge base answers, AI assistance for support agents, and human
handoff. AI handles routine inquiries around the clock, reducing support costs and freeing your team to follow up on
complex cases.

![ChatWiki customer support platform overview](./imgs/en/product-positioning.png)

## ✨ Core Features

### 💬 Omnichannel Support

- **Automatic replies for unverified WeChat Official Accounts.** An industry first, with support for text, voice
  messages, images, Mini Program cards, and videos.

- **Channels in China.** Manage inquiries from WeChat Official Account messages and comments, WeChat Mini Programs,
  WeChat Customer Service, WeCom bots, Feishu bots, DingTalk bots, website chat widgets, and web apps. Connect your own
  business systems with an API key.

- **International channels.** Bring Messenger, Telegram, LINE, and WhatsApp conversations into one dashboard and send
  automatic replies across time zones.

![Omnichannel support](./imgs/en/omnichannel.png)

### 🤖 AI-Powered Replies

- **Document knowledge base.** Import content from URLs, upload documents in batches, or connect through the API.
  Choose AI-assisted, Q&A, or parent-child chunking and use vector, full-text, or hybrid search to ground answers in
  company content.

- **Q&A knowledge base.** Extract question-and-answer pairs from uploaded documents, group unanswered questions
  automatically, and summarize common FAQs from conversations handled by human agents.

- **Reply customization.** Set system prompts, welcome messages, and fallback replies. Configure smart menus to guide
  customers through the options for each support scenario.

![AI-powered replies and knowledge bases](./imgs/en/ai-customer-service.png)

### 🤖 AI Agent Mode

For complex, multi-turn inquiries, agents use their configured personas and knowledge bases to understand the
conversation, break down requests, and call tools to complete tasks.

- **Context and planning.** Use the persona and knowledge base to track context across turns, interpret requests, and
  plan the steps needed to resolve them.

- **Skills.** Equip agents with workflows, plugins, MCP tools, and built-in tools from the Skill menu.

- **Tool calls and workflow execution.** Run workflows and use bidirectional MCP services to look up information and
  complete multi-step tasks within existing business processes.

![AI agent mode and skills](./imgs/en/agent-customer-service.png)

### 🙋 Human Handoff and Support Workspace

- **Human handoff.** Let bots handle routine inquiries, then assign complex conversations to human agents and
  coordinate assignments across your support team.

- **Conversation history and feedback.** Review complete conversations, Q&A feedback, and thumbs-up or thumbs-down
  ratings on bot replies.

- **Analytics.** Filter statistics by date and export the data to measure bot performance.

![Human handoff and support workspace](./imgs/en/human-agent-collaboration.png)

### ⚙️ Platform Capabilities and Integrations

- **Model support.** Use more than 20 popular models, including models from DeepSeek and OpenAI, as well as Doubao Pro,
  Qwen Max, and Claude.

- **Workflow orchestration.** Build conversational and scheduled workflows with workflow nodes, bidirectional MCP,
  agent mode, and user interactions. Use them to route inquiries and automate replies.

- **Account permissions.** Isolate access to data with admin, editor, and viewer roles. Configure an IP allowlist and
  retain login logs indefinitely.

![Platform capabilities and integrations](./imgs/en/system-integration.png)

## 🛸 UI

- 🌍 [Try ChatWiki for free](https://chatwiki.com/)

## 🚀 One-Click Deployment

ChatWiki Community Edition is deployed using Docker and can be installed in just a few simple steps:

```
# Install Docker
sudo curl -sSL https://get.docker.com/ | CHANNEL=stable sh
# Clone the project
git clone https://github.com/zhimaAi/chatwiki.git
cd chatwiki/docker
# Start the service
docker compose up -d
# Start using it, access via IP:port (ensure the specified port ${CHAT_SERVICE_PORT}, default 18080, is open)
# Default username: admin
# Default password: chatwiki.com@123
```

For any issues or suggestions during installation and deployment,
please [contact us](https://github.com/zhimaAi/chatwiki?tab=readme-ov-file#contact-us) or refer to
the [help documentation](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1?source=aHR0cHM6Ly9jaGF0d2lraS5jb20v) for
assistance. You can also check the guides below.

- [Installing ChatWiki via Installation Assistant](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/tvwn5npk63aqikq1)

- [One-Click Deploy ChatWiki Community Edition](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/wql8ekkylbwegbzo)

- [Docker Mirror Site Installation + Offline Installation](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/aa3htgexhdocyagr)

- [Deploy ChatWiki Without Docker](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/klriercbhpy97o0g)

- [Deploy ChatWiki Community Edition on Baota Linux Panel](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/gefgwdfnclua7d9y)

- [Deploy ChatWiki Community Edition with 1Panel](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/munvto5g1ctc1gcu)

- [How to Configure Model Providers and Supported Models](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/pn79lkvl53bo0xxm)

- [Local Model Deployment](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/evmy0rr9gr2gp2i0)

- [How to Configure External Services and Domain for Push Notifications](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/nfk4slc95s4i8u4v)

- [How to Obtain Large Model API Keys](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1/lx3ho90skq95dpdq)

## 💻 Tech Stack

----

- Frontend: vue.js

- Backend: golang + python

- Database: PostgreSQL16 + pgvector + zhparser

<h2>🏡 Community & Contact Us <a name="contact-us"></a></h2>

----
Feel free to contact us for help or to provide suggestions to improve ChatWiki. You can reach us through:

- **Help:** Check
  the [help documentation](https://www.yuque.com/zhimaxiaoshiwangluo/pggco1?source=aHR0cHM6Ly9jaGF0d2lraS5jb20v)
- **Email:** Send an email to [jarvis@2bai.com.cn](mailto:jarvis@2bai.com.cn) to contact us.
- **WeChat:** Scan the QR code below to join the ChatWiki tech community group. Please add the note "chatwiki" when
  adding.

<p align="left"><img src="./imgs/contact-us.png" alt="contact-us"></p>

## 📖 **Changelog**

---
For the complete changelog, please click 👉️👉️[UpdateLog.md](./UpdateLog.md)

**2026/12/04**

1.Generic error messages now include error codes so the backend can look up the underlying issue<br/>
2.Added second-level groups to Q&A and standard knowledge bases<br/>
3.Bulk imports into Q&A knowledge bases can now match Q&A groups from the source document<br/>
4.Knowledge base retrieval settings now support returning the corresponding group information<br/>
5.Chatbot and Agent prompts now support inserting the `openid` system variable<br/>
6.The sidebar in the redesigned chat interface can now be collapsed<br/>
7.[STD] Cloud Edition Analytics now supports exporting all statistics<br/>
8.Data table rows now store their values in JSONB<br/>
9.Fixed the XLSX file format for data table import failure details<br/>

**2026/11/27**

1.Optimized the K value in the BM25 division algorithm to align the BM25 relevant/irrelevant cutoff with the vector
search cutoff<br/>
2.Fixed workflow HTTP request nodes throwing errors when a JsonBody variable placeholder value contains special
characters that need escaping<br/>
3.[STD] The API now returns an extra flag field when human handoff is triggered outside handoff hours<br/>
4.Added support for configuring a dedicated Runner container instance for Agent command execution<br/>
5.Added a multimodal filter switch to the chatbot knowledge base only mode<br/>
6.Added a system-level prompt injection guard to Agent bots<br/>
7.Added a script for setting ACL permissions on the runtime directory<br/>

**2026/11/20**

1.Kept left sidebar menu positions consistent when switching apps<br/>
2.Apps in the upper-left corner of the new UI now appear in a fixed order<br/>
3.Added drafts for chatbots. Edits take effect after publishing<br/>
4.Workflow HTTP request nodes now require URLs with domain names that resolve to public IP addresses<br/>
5.Fixed an API security issue in the custom domain deployment service<br/>
6.AI prompt optimization now uses a fixed maximum of 30,720 tokens<br/>
7.Chat window settings on the conversation page now reflect the latest draft<br/>
8.Added a data export dialog to guide users when exporting chatbots as `.csl` files<br/>
9.Analytics now supports exporting all statistics<br/>
10.Improved loading performance for the new WebApp and website embeds<br/>
11.Knowledge base import history now shows why imports failed<br/>
12.Upgraded Nginx in the Docker image to 1.31.9<br/>

## License

---

This project follows the [ChatWiki Open Source License](https://github.com/zhimaAi/chatwiki/blob/main/LICENSE).
The [ChatWiki Open Source License](https://github.com/zhimaAi/chatwiki/blob/main/LICENSE) is based on the Apache License
2.0, but with additional restrictions:

1. ChatWiki is free for individual users, including non-commercial or commercial activities conducted by individuals.
2. Any company, organization, institution, or team that uses ChatWiki for commercial purposes must contact us to obtain
   a commercial license.
3. When using ChatWiki's frontend components, you may not remove or modify the "ChatWiki" logo, trademark, or copyright
   notice contained therein.

**The full license text can be found in the [LICENSE](./LICENSE) file. For commercial licensing,
please [contact us](#contact-us).**
