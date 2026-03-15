<template>
  <AppLayout>
    <div class="mx-auto max-w-7xl space-y-8 pb-12">
      <div class="text-center">
        <h1 class="text-3xl font-bold text-gray-900 dark:text-white">
          使用指南
        </h1>
        <p class="mt-2 text-gray-500 dark:text-gray-400">
          左侧选择教程目录，右侧查看当前章节内容
        </p>
      </div>

      <div class="grid gap-6 lg:grid-cols-[280px_minmax(0,1fr)] xl:gap-8">
        <aside class="space-y-4 lg:sticky lg:top-6 self-start">
          <nav class="card p-3">
            <div class="px-3 pb-3 pt-1">
              <h2 class="text-sm font-semibold text-gray-900 dark:text-white">教程目录</h2>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">点击章节后切换右侧内容</p>
            </div>
            <div class="flex gap-3 overflow-x-auto px-1 pb-1 lg:flex-col lg:overflow-visible">
              <button
                v-for="section in sections"
                :key="section.id"
                @click="setActiveSection(section.id)"
                :class="[
                  'group min-w-[180px] rounded-2xl border px-4 py-3 text-left transition-all lg:min-w-0',
                  activeSection === section.id
                    ? 'border-primary-200 bg-primary-50 text-primary-700 shadow-sm dark:border-primary-800/60 dark:bg-primary-900/20 dark:text-primary-300'
                    : 'border-gray-200 bg-white text-gray-700 hover:border-primary-200 hover:bg-primary-50/60 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300 dark:hover:border-primary-800/60 dark:hover:bg-primary-900/10'
                ]"
              >
                <div class="flex items-start gap-3">
                  <span
                    :class="[
                      'mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-xs font-bold',
                      activeSection === section.id
                        ? 'bg-primary-500 text-white'
                        : 'bg-gray-100 text-gray-600 group-hover:bg-primary-100 group-hover:text-primary-700 dark:bg-dark-700 dark:text-gray-300 dark:group-hover:bg-primary-900/40 dark:group-hover:text-primary-300'
                    ]"
                  >
                    {{ section.step }}
                  </span>
                  <div class="min-w-0">
                    <div class="text-sm font-semibold">{{ section.label }}</div>
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      {{ section.desc }}
                    </p>
                  </div>
                </div>
              </button>
            </div>
          </nav>

          <div class="overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-sm dark:border-dark-700 dark:bg-dark-800">
            <div class="border-b border-gray-100 px-4 py-3 dark:border-dark-700">
              <h2 class="text-sm font-semibold text-gray-900 dark:text-white">微信售后群</h2>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">进群后可获取售后支持与使用答疑</p>
            </div>
            <GuideImage :src="guideGroupImageSrc" alt="微信售后群" img-class="mx-auto max-w-sm" />
          </div>
        </aside>

        <div class="min-w-0">
          <section v-if="activeSection === 'section-install'">
        <SectionHeader :step="1" title="客户端安装教程" desc="选择您偏好的客户端，按步骤完成安装" />

        <div class="card mt-4 overflow-hidden">
          <!-- Tabs -->
          <div class="border-b border-gray-200 dark:border-dark-700">
            <nav class="flex">
              <button
                v-for="tab in installTabs"
                :key="tab.id"
                @click="activeInstallTab = tab.id"
                :class="[
                  'flex-1 py-3 px-4 text-center text-sm font-medium border-b-2 transition-colors',
                  activeInstallTab === tab.id
                    ? 'border-primary-500 text-primary-600 dark:text-primary-400 bg-primary-50/50 dark:bg-primary-900/10'
                    : 'border-transparent text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300'
                ]"
              >
                {{ tab.label }}
                <span v-if="tab.badge" class="ml-1.5 inline-flex items-center rounded-full bg-primary-100 dark:bg-primary-900/30 px-2 py-0.5 text-[10px] font-medium text-primary-700 dark:text-primary-300">
                  {{ tab.badge }}
                </span>
              </button>
            </nav>
          </div>

          <!-- VSCode Tab -->
          <div v-if="activeInstallTab === 'vscode'" class="p-6 space-y-4">
            <StepCard :step="1" title="安装 Codex VSCode 插件">
              <p class="text-sm text-gray-600 dark:text-gray-400">
                打开 VSCode，在扩展商店中搜索 "Codex"，找到 OpenAI Codex 插件并点击安装。
              </p>
              <div class="mt-3 rounded-lg bg-primary-50/50 px-4 py-3 text-sm text-primary-700 dark:bg-primary-900/20 dark:text-primary-300">
                安装完成后，VSCode 侧边栏会出现 Codex 图标，点击即可开始使用。
              </div>
              <GuideImage src="/guide/15-vscode-plugin.png" alt="VSCode 插件安装截图" />
            </StepCard>
          </div>

          <!-- CLI Tab -->
          <div v-if="activeInstallTab === 'cli'" class="p-6 space-y-4">
            <StepCard :step="1" title="安装 Node.js">
              <p class="text-sm text-gray-600 dark:text-gray-400 mb-3">
                Codex CLI 需要 Node.js 运行环境。请先下载并安装 Node.js。
              </p>
              <div class="flex flex-wrap gap-3">
                <a
                  :href="nodeDownloadUrl"
                  target="_blank"
                  rel="noopener"
                  class="inline-flex items-center gap-1.5 rounded-lg bg-green-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-green-700 transition-colors"
                >
                  <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" /></svg>
                  {{ nodeDownloadLabel }}
                </a>
                <a
                  href="https://nodejs.org/en/download"
                  target="_blank"
                  rel="noopener"
                  class="inline-flex items-center gap-1 rounded-lg border border-gray-300 dark:border-dark-600 px-4 py-2 text-sm text-gray-600 dark:text-gray-400 hover:bg-gray-50 dark:hover:bg-dark-700 transition-colors"
                >
                  其他系统版本
                </a>
              </div>
            </StepCard>
            <StepCard :step="2" title="安装 Codex CLI">
              <p class="text-sm text-gray-600 dark:text-gray-400 mb-3">
                打开终端，运行以下命令全局安装 Codex CLI：
              </p>
              <CodeBlock code="npm install -g @openai/codex" />
            </StepCard>
            <StepCard :step="3" title="验证安装">
              <p class="text-sm text-gray-600 dark:text-gray-400 mb-3">
                安装完成后，运行以下命令验证是否安装成功：
              </p>
              <CodeBlock code="codex --version" />
            </StepCard>
          </div>
        </div>

        <!-- Completion Banner -->
        <div class="mt-4 rounded-2xl border border-primary-200/50 bg-primary-50/60 p-6 text-center dark:border-primary-800/50 dark:bg-primary-900/10">
          <p class="text-sm font-semibold text-primary-700 dark:text-primary-300">
            安装完成！恭喜！Codex CLI 和 VSCode 插件已安装完成。
          </p>
          <p class="mt-1 text-sm text-primary-600 dark:text-primary-400">
            接下来请前往兑换页面，充值并激活您的账户。
          </p>
          <button
            @click="goToRedeem"
            class="mt-3 inline-flex items-center gap-2 rounded-lg bg-primary-500 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-600 transition-colors"
          >
            去兑换页面 &rarr;
          </button>
        </div>
          </section>

          <section v-else-if="activeSection === 'section-redeem'">
        <SectionHeader :step="2" title="兑换码使用指南" desc="按照以下步骤，轻松完成兑换码兑换" />

        <div class="card mt-4 overflow-hidden">
          <!-- Tabs: New/Old Customer -->
          <div class="border-b border-gray-200 dark:border-dark-700">
            <nav class="flex">
              <button
                v-for="tab in redeemTabs"
                :key="tab.id"
                @click="activeRedeemTab = tab.id"
                :class="[
                  'flex-1 py-3 px-4 text-center text-sm font-medium border-b-2 transition-colors',
                  activeRedeemTab === tab.id
                    ? 'border-primary-500 text-primary-600 dark:text-primary-400 bg-primary-50/50 dark:bg-primary-900/10'
                    : 'border-transparent text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300'
                ]"
              >
                {{ tab.label }}
              </button>
            </nav>
          </div>

          <!-- Both tabs share the same steps -->
          <div class="p-6 space-y-6">
            <StepCard :step="1" title="注册账号">
              <p class="text-sm text-gray-600 dark:text-gray-400">
                访问本站，点击首页「登录」按钮，再点击「注册新账号」。填写您的邮箱地址和密码（至少6位），点击「创建账户」完成注册。
              </p>
              <div class="mt-2 rounded-lg bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 px-3 py-2">
                <p class="text-xs text-blue-700 dark:text-blue-300">建议使用常用邮箱注册，方便后续找回密码。</p>
              </div>
              <GuideImage src="/guide/redeem-new-1.png" alt="注册账号截图" />
            </StepCard>

            <StepCard :step="2" title="使用兑换码">
              <p class="text-sm text-gray-600 dark:text-gray-400">
                注册并登录后，在左侧导航栏点击「兑换」进入兑换页面。将您收到的兑换码完整粘贴到输入框中，点击「确认」按钮。
              </p>
              <div class="mt-2 rounded-lg bg-yellow-50 dark:bg-yellow-900/20 border border-yellow-200 dark:border-yellow-800 px-3 py-2">
                <p class="text-xs text-yellow-700 dark:text-yellow-300">兑换码请完整粘贴，注意不要多复制前后的空格。</p>
              </div>
              <GuideImage src="/guide/redeem-new-2.png" alt="使用兑换码截图" />
            </StepCard>

            <StepCard :step="3" title="确认订阅激活">
              <p class="text-sm text-gray-600 dark:text-gray-400">
                兑换成功后，在左侧导航栏点击「我的订阅」。确认订阅卡片显示「有效」状态，并查看额度和到期时间。
              </p>
              <div class="mt-2 rounded-lg bg-green-50 dark:bg-green-900/20 border border-green-200 dark:border-green-800 px-3 py-2">
                <p class="text-xs text-green-700 dark:text-green-300">如额度未刷新，请稍等片刻后刷新页面。</p>
              </div>
              <GuideImage src="/guide/redeem-new-3.png" alt="确认订阅截图" />
            </StepCard>
          </div>
        </div>

        <!-- Completion Banner -->
        <div class="mt-4 rounded-2xl border border-primary-200/50 bg-primary-50/60 p-6 text-center dark:border-primary-800/50 dark:bg-primary-900/10">
          <p class="text-sm font-semibold text-primary-700 dark:text-primary-300">
            兑换完成！接下来创建 API 密钥
          </p>
          <p class="mt-1 text-sm text-primary-600 dark:text-primary-400">
            订阅已激活，接下来请前往 API 密钥页面，创建密钥并获取接入配置。
          </p>
          <button
            @click="goToKeys"
            class="mt-3 inline-flex items-center gap-2 rounded-lg bg-primary-500 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-600 transition-colors"
          >
            去 API 密钥页面 &rarr;
          </button>
        </div>
          </section>

          <section v-else-if="activeSection === 'section-apikey'">
        <SectionHeader :step="3" title="API 密钥使用教程" desc="创建密钥并获取各平台接入配置" />

        <div class="card mt-4 p-6 space-y-6">
          <StepCard :step="1" title="进入 API 密钥页面">
            <p class="text-sm text-gray-600 dark:text-gray-400">
              在左侧导航栏点击「API 密钥」，进入密钥管理页面。这里可以创建和管理您的 API 密钥。
            </p>
            <GuideImage src="/guide/redeem-new-4.png" alt="API 密钥页面截图" />
          </StepCard>

          <StepCard :step="2" title="创建 API 密钥">
            <p class="text-sm text-gray-600 dark:text-gray-400">
              点击右上角「+ 创建密钥」按钮，在弹出的对话框中输入密钥名称（如"测试"），在「分组」下拉菜单中选择您的订阅套餐，点击「创建」。
            </p>
            <GuideImage src="/guide/redeem-new-5.png" alt="创建 API 密钥截图" />
          </StepCard>

          <StepCard :step="3" title="获取接入配置">
            <p class="text-sm text-gray-600 dark:text-gray-400">
              密钥创建成功后，在密钥列表的操作列点击「使用密钥」按钮。弹窗将展示 Codex CLI / Codex VSCode 插件 / Codex APP / Opencode CLI / Opencode 客户端的接入配置方式，按说明操作即可完成接入。
            </p>
            <GuideImage src="/guide/use-key-dialog.png" alt="使用密钥弹窗截图" />
            <GuideImage src="/guide/redeem-new-6.png" alt="密钥配置详情截图" />
          </StepCard>
        </div>
          </section>

          <section v-else-if="activeSection === 'section-ccs'">
        <SectionHeader :step="4" title="CCS（Claude Code Switch）接入" desc="通过 CC Switch 一键导入客户端配置" />

        <div class="card mt-4 p-6 space-y-6">
          <StepCard :step="1" title="先安装并打开 CC Switch">
            <p class="text-sm text-gray-600 dark:text-gray-400">
              请先确保本机已经安装并能正常打开 Claude Code Switch（CCS）。如果本机没有注册
              <code class="rounded bg-gray-100 px-1 dark:bg-dark-700">ccswitch://</code>
              协议，后续点击导入时会失败。
            </p>
            <div class="rounded-lg bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800 px-3 py-2">
              <p class="text-xs text-amber-700 dark:text-amber-300">
                如果浏览器点击导入后没有自动打开 CCS，一般就是客户端未安装或协议未注册。
              </p>
            </div>
          </StepCard>

          <StepCard :step="2" title="在 API 密钥页面点击导入到 CC Switch">
            <p class="text-sm text-gray-600 dark:text-gray-400">
              进入 API 密钥页面，找到对应密钥后点击「导入到 CC Switch」。系统会根据分组平台自动生成导入配置并唤起 CCS。
            </p>
            <div class="rounded-lg bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 px-3 py-2">
              <p class="text-xs text-blue-700 dark:text-blue-300">
                OpenAI 分组会导入为 Codex，Anthropic 分组会导入为 Claude，Gemini 分组会导入为 Gemini。Antigravity 分组会先让你选择导入到 Claude Code 还是 Gemini CLI。
              </p>
            </div>
            <button
              @click="goToKeys"
              class="inline-flex items-center gap-2 rounded-lg bg-primary-500 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-600 transition-colors"
            >
              去 API 密钥页面 &rarr;
            </button>
          </StepCard>

          <StepCard :step="3" title="确认 provider 导入成功并开始使用">
            <p class="text-sm text-gray-600 dark:text-gray-400">
              导入成功后，CCS 中会新增一个名为
              <code class="rounded bg-gray-100 px-1 dark:bg-dark-700">sub2api</code>
              的 provider。随后在 CCS 里切换到对应客户端配置即可开始使用。
            </p>
            <div class="rounded-lg bg-green-50 dark:bg-green-900/20 border border-green-200 dark:border-green-800 px-3 py-2">
              <p class="text-xs text-green-700 dark:text-green-300">
                如果你只是想快速接入，不想手动改配置文件，CCS 是最省事的方式之一。
              </p>
            </div>
          </StepCard>
        </div>
          </section>

          <section v-else-if="activeSection === 'section-opencode'">
        <SectionHeader :step="5" title="OpenCode 接入教程" desc="使用 opencode.json 完成接入配置" />

        <div class="card mt-4 p-6 space-y-6">
          <StepCard :step="1" title="打开 API 密钥页的“使用密钥”弹窗">
            <p class="text-sm text-gray-600 dark:text-gray-400">
              在 API 密钥页面找到目标密钥，点击「使用密钥」，然后切换到
              <code class="rounded bg-gray-100 px-1 dark:bg-dark-700">OpenCode</code>
              或
              <code class="rounded bg-gray-100 px-1 dark:bg-dark-700">OpenCode CLI</code>
              标签。
            </p>
            <GuideImage src="/guide/use-key-dialog.png" alt="使用密钥弹窗截图" />
          </StepCard>

          <StepCard :step="2" title="写入 opencode.json 配置文件">
            <p class="text-sm text-gray-600 dark:text-gray-400">
              推荐直接使用弹窗里生成的配置；如果你想手动维护，也可以参考下面的示例写入配置文件。
            </p>
            <div class="rounded-lg bg-yellow-50 dark:bg-yellow-900/20 border border-yellow-200 dark:border-yellow-800 px-3 py-2">
              <p class="text-xs text-yellow-700 dark:text-yellow-300">
                配置文件通常位于
                <code class="rounded bg-yellow-100 dark:bg-yellow-900/40 px-1">~/.config/opencode/opencode.json</code>
                ，Windows 可放在
                <code class="rounded bg-yellow-100 dark:bg-yellow-900/40 px-1">%USERPROFILE%\.config\opencode\opencode.json</code>
                。
              </p>
            </div>
            <CodeBlock :code="openCodeConfigExample" filename="opencode.json" />
          </StepCard>

          <StepCard :step="3" title="启动 OpenCode 并选择模型">
            <p class="text-sm text-gray-600 dark:text-gray-400">
              保存完成后重启 OpenCode / OpenCode CLI。模型列表里可直接选择
              <code class="rounded bg-gray-100 px-1 dark:bg-dark-700">gpt-5.4@opencode-low</code>
              、
              <code class="rounded bg-gray-100 px-1 dark:bg-dark-700">gpt-5.4@opencode-medium</code>
              等别名开始使用。
            </p>
            <div class="rounded-lg bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 px-3 py-2">
              <p class="text-xs text-blue-700 dark:text-blue-300">
                如果不想手动建文件，直接在“使用密钥”弹窗里复制官方生成的 OpenCode 配置即可，和站点当前 API 地址保持一致。
              </p>
            </div>
          </StepCard>
        </div>
          </section>

          <section v-else-if="activeSection === 'section-openclaw'">
        <SectionHeader :step="6" title="OpenClaw 接入教程" desc="用 AI 快速接入（推荐）" />

        <!-- Tips -->
        <div class="mt-4 space-y-3">
          <div class="rounded-lg bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 p-4">
            <p class="text-sm text-blue-800 dark:text-blue-200">
              <span class="font-semibold">以下操作流程和提示词适用于 Codex、OpenCode、Cursor、Trae 等主流 AI Agent</span>，示例以 Claude Code 为例，你可以使用任意外部 Agent 完成这些步骤。
            </p>
          </div>
          <div class="rounded-lg bg-indigo-50 dark:bg-indigo-900/20 border border-indigo-200 dark:border-indigo-800 p-4">
            <p class="text-sm font-semibold text-indigo-800 dark:text-indigo-200">
              须知零：必须先把 Codex 配好
            </p>
            <p class="mt-1 text-sm text-indigo-700 dark:text-indigo-300">
              在接入 OpenClaw 之前，请先完成前面的 Codex 客户端安装和 API 密钥配置，确保你已经可以用 Codex 正常调用本站模型。否则后面的 Skill 安装和配置提示词无法顺利执行。
            </p>
            <button
              @click="setActiveSection('section-install')"
              class="mt-3 inline-flex items-center gap-2 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-indigo-700 transition-colors"
            >
              去 Codex 教程 &rarr;
            </button>
          </div>
          <div class="rounded-lg bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800 p-4">
            <p class="text-sm font-semibold text-amber-800 dark:text-amber-200">
              须知一：必须先安装 Skill
            </p>
            <p class="mt-1 text-sm text-amber-700 dark:text-amber-300">
              在配置 OpenClaw 之前，必须先完成 Step 1 安装 openclaw-config Skill，否则 AI 无法获取正确的配置文档。
            </p>
          </div>
          <div class="rounded-lg bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 p-4">
            <p class="text-sm font-semibold text-red-800 dark:text-red-200">
              须知二：禁止用 OpenClaw 给自己配置
            </p>
            <p class="mt-1 text-sm text-red-700 dark:text-red-300">
              请使用外部 Agent（如 Codex、Claude Code）完成配置，不要在 OpenClaw 内部让 AI 配置自身。
            </p>
          </div>
        </div>

        <div class="card mt-4 p-6 space-y-6">
          <!-- Step 1: Install Skill -->
          <StepCard :step="1" title="安装 openclaw-config Skill">
            <p class="text-sm text-gray-600 dark:text-gray-400 mb-3">
              将以下提示词粘贴给 Claude Code（或其他 AI Agent），让其自动安装官方 openclaw-config Skill。该 Skill 包含 OpenClaw 的完整配置文档，可让 AI 准确完成后续配置工作。
            </p>
            <div class="mb-2 text-xs font-medium text-gray-500 dark:text-gray-400">提示词</div>
            <CodeBlock code="帮我安装这个skill：npx skills add https://github.com/adisinghstudent/easyclaw --skill openclaw-config" />
            <GuideImage src="/guide/openclaw1.png" alt="安装 Skill 提示词截图" />
            <GuideImage src="/guide/openclaw2.png" alt="Skill 安装完成截图" />
          </StepCard>

          <!-- Step 2: Verify Skill -->
          <StepCard :step="2" title="验证 Skill 是否成功加载">
            <p class="text-sm text-gray-600 dark:text-gray-400 mb-3">
              安装完成后，在 Claude Code 中新建一个对话（New Chat），将以下提示词发送给 AI，确认 openclaw-config Skill 已正确加载。验证这一步可避免后续配置因 Skill 未加载而失败。
            </p>
            <div class="mb-2 text-xs font-medium text-gray-500 dark:text-gray-400">提示词</div>
            <CodeBlock code="请你测试openclaw-config这个skill是否成功加载" />
            <GuideImage src="/guide/openclaw3.png" alt="验证 Skill 提示词截图" />
            <GuideImage src="/guide/openclaw4.png" alt="Skill 验证结果截图" />
          </StepCard>

          <!-- Step 3: Configure -->
          <StepCard :step="3" title="发送 API 信息并测试更新配置">
            <p class="text-sm text-gray-600 dark:text-gray-400 mb-3">
              Skill 验证通过后，将以下提示词（已包含参考 JSON）整段发送给 AI，AI 将自动接入并完成三轮工具调用测试，测试通过后再更新各频道配置。
            </p>
            <div class="mb-3 rounded-lg bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 px-3 py-2">
              <p class="text-xs text-blue-700 dark:text-blue-300">
                本站接 OpenClaw 时请使用 <code class="rounded bg-blue-100 dark:bg-blue-900/40 px-1">openai-responses</code>，并显式设置 <code class="rounded bg-blue-100 dark:bg-blue-900/40 px-1">User-Agent: Mozilla/5.0</code>。否则部分网络环境下可能出现 <code class="rounded bg-blue-100 dark:bg-blue-900/40 px-1">403 Your request was blocked.</code>。
              </p>
            </div>
            <div class="mb-2 rounded-lg bg-yellow-50 dark:bg-yellow-900/20 border border-yellow-200 dark:border-yellow-800 px-3 py-2">
              <p class="text-xs text-yellow-700 dark:text-yellow-300">
                请先复制提示词，再将其中的 <code class="rounded bg-yellow-100 dark:bg-yellow-900/40 px-1">&lt;换成你的apikey&gt;</code> 替换为你在本站 API 密钥页面获取的真实 API Key
              </p>
            </div>
            <div class="mb-2 text-xs font-medium text-gray-500 dark:text-gray-400">提示词</div>
            <CodeBlock :code="openclawConfigPrompt" />
            <GuideImage src="/guide/openclaw5.png" alt="配置提示词截图" />
            <GuideImage src="/guide/gpt-5.4.png" alt="模型选择截图" />
            <GuideImage src="/guide/openclaw6.png" alt="配置完成截图" />
          </StepCard>
        </div>
          </section>

          <section v-else-if="activeSection === 'section-faq'">
        <SectionHeader :step="7" title="常见问题" desc="遇到问题？先看看这里" />

        <div class="mt-4 space-y-3">
          <details
            v-for="(faq, index) in faqs"
            :key="index"
            class="card group"
          >
            <summary class="flex cursor-pointer items-center justify-between p-4 font-medium text-gray-900 dark:text-white select-none">
              <span class="text-sm">{{ faq.q }}</span>
              <svg
                class="h-5 w-5 shrink-0 text-gray-400 transition-transform group-open:rotate-180"
                fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5"
              >
                <path stroke-linecap="round" stroke-linejoin="round" d="m19.5 8.25-7.5 7.5-7.5-7.5" />
              </svg>
            </summary>
            <div class="border-t border-gray-100 dark:border-dark-700 px-4 pb-4 pt-3">
              <p class="text-sm text-gray-600 dark:text-gray-400 whitespace-pre-line">{{ faq.a }}</p>
            </div>
          </details>
        </div>
          </section>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, h, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores'

// --- Sub-components (inline) ---

const SectionHeader = {
  props: {
    step: { type: Number, required: true },
    title: { type: String, required: true },
    desc: { type: String, default: '' }
  },
  setup(props: { step: number; title: string; desc: string }) {
    return () =>
      h('div', { class: 'flex items-start gap-4' }, [
        h(
          'div',
          {
            class:
              'flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-primary-500 to-primary-600 text-lg font-bold text-white shadow-lg shadow-primary-500/30'
          },
          String(props.step)
        ),
        h('div', [
          h('h2', { class: 'text-xl font-bold text-gray-900 dark:text-white' }, props.title),
          props.desc
            ? h('p', { class: 'mt-1 text-sm text-gray-500 dark:text-gray-400' }, props.desc)
            : null
        ])
      ])
  }
}

const StepCard = {
  props: {
    step: { type: Number, required: true },
    title: { type: String, required: true }
  },
  setup(props: { step: number; title: string }, { slots }: { slots: any }) {
    return () =>
      h(
        'div',
        {
          class:
            'rounded-2xl border border-gray-200/50 bg-white/60 p-6 backdrop-blur-sm dark:border-dark-700/50 dark:bg-dark-800/60'
        },
        [
          h('div', { class: 'flex items-center gap-3 mb-4' }, [
            h(
              'div',
              {
                class:
                  'flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-primary-500 to-primary-600 text-sm font-bold text-white shadow-lg shadow-primary-500/30'
              },
              String(props.step)
            ),
            h(
              'h3',
              { class: 'text-base font-semibold text-gray-900 dark:text-white' },
              props.title
            )
          ]),
          h('div', { class: 'space-y-3' }, slots.default?.())
        ]
      )
  }
}

const CodeBlock = {
  props: {
    code: { type: String, required: true },
    filename: { type: String, default: '' }
  },
  setup(props: { code: string; filename: string }) {
    const copied = ref(false)

    function copy() {
      navigator.clipboard.writeText(props.code).then(() => {
        copied.value = true
        setTimeout(() => {
          copied.value = false
        }, 2000)
      })
    }

    return () =>
      h('div', { class: 'rounded-lg overflow-hidden border border-gray-200 dark:border-dark-600' }, [
        h(
          'div',
          {
            class:
              'flex items-center justify-between bg-gray-100 dark:bg-dark-700 px-4 py-2 text-xs text-gray-500 dark:text-gray-400'
          },
          [
            h('span', { class: 'font-medium' }, props.filename || ''),
            h(
              'button',
              {
                onClick: copy,
                class:
                  'inline-flex items-center gap-1 rounded px-2 py-1 text-xs hover:bg-gray-200 dark:hover:bg-dark-600 transition-colors'
              },
              copied.value ? '已复制' : '复制'
            )
          ]
        ),
        h('div', { class: 'relative bg-gray-900 dark:bg-dark-900' }, [
          h(
            'pre',
            { class: 'overflow-x-auto p-4 text-sm leading-relaxed text-gray-100' },
            h('code', null, props.code)
          )
        ])
      ])
  }
}

const GUIDE_IMG_VER = '20260311b'

const GuideImage = {
  props: {
    src: { type: String, required: true },
    alt: { type: String, default: '' },
    imgClass: { type: String, default: '' }
  },
  setup(props: { src: string; alt: string; imgClass: string }) {
    const resolveImageSrc = (src: string) => {
      if (!src || src.startsWith('data:')) return src
      return `${src}${src.includes('?') ? '&' : '?'}v=${GUIDE_IMG_VER}`
    }

    return () =>
      h('div', { class: 'mt-4' }, [
        h('img', {
          src: resolveImageSrc(props.src),
          alt: props.alt,
          class: `w-full rounded-xl border border-gray-200 dark:border-dark-600 shadow-sm ${props.imgClass}`.trim(),
          loading: 'lazy'
        })
      ])
  }
}

// --- Data ---

const sections = [
  { id: 'section-install', step: 1, label: '客户端安装', desc: 'CLI / VSCode 安装与验证' },
  { id: 'section-redeem', step: 2, label: '兑换码使用', desc: '注册、兑换与激活订阅' },
  { id: 'section-apikey', step: 3, label: 'API 密钥', desc: '创建密钥并获取接入配置' },
  { id: 'section-ccs', step: 4, label: 'CCS 接入', desc: 'Claude Code Switch 一键导入' },
  { id: 'section-opencode', step: 5, label: 'OpenCode 接入', desc: 'OpenCode / OpenCode CLI 配置' },
  { id: 'section-openclaw', step: 6, label: 'OpenClaw 接入', desc: '外部 Agent 配置教程' },
  { id: 'section-faq', step: 7, label: '常见问题', desc: '常见故障和说明' }
]

const activeInstallTab = ref('vscode')
const activeRedeemTab = ref('new')
const activeSection = ref(sections[0].id)
const router = useRouter()
const appStore = useAppStore()

const guideGroupImageSrc = computed(
  () => appStore.cachedPublicSettings?.guide_group_image || '/guide/group.jpg'
)

const userOS = computed(() => {
  const ua = navigator.userAgent.toLowerCase()
  if (ua.includes('win')) return 'windows'
  if (ua.includes('mac')) return 'mac'
  return 'linux'
})

const nodeVersion = '24.14.0'

const nodeDownloadUrl = computed(() => {
  if (userOS.value === 'windows') return `https://nodejs.org/dist/v${nodeVersion}/node-v${nodeVersion}-x64.msi`
  if (userOS.value === 'mac') return `https://nodejs.org/dist/v${nodeVersion}/node-v${nodeVersion}.pkg`
  return 'https://nodejs.org/en/download'
})

const nodeDownloadLabel = computed(() => {
  if (userOS.value === 'windows') return '下载 Windows 版 Node.js'
  if (userOS.value === 'mac') return '下载 macOS 版 Node.js'
  return '下载 Node.js'
})

const installTabs = [
  { id: 'vscode', label: 'VSCode 插件安装', badge: '推荐' },
  { id: 'cli', label: 'Codex CLI 安装', badge: '' }
]

const redeemTabs = [
  { id: 'new', label: '新客户' },
  { id: 'old', label: '老客户' }
]

const openclawConfigPrompt = `使用openclaw-config为我的openclaw接入gpt-5.4作为主模型并完成三轮工具调用测试，测试通过之后再更新各频道配置。以下是参考json：
{
  "models": {
    "mode": "merge",
    "providers": {
      "openai": {
        "baseUrl": "https://risingsun.top/v1",
        "apiKey": "<换成你的apikey>",
        "api": "openai-responses",
        "headers": {
          "User-Agent": "Mozilla/5.0"
        },
        "models": [
          {
            "id": "gpt-5.4",
            "contextWindow": 1048576,
            "maxOutputTokens": 65536,
            "supportedFeatures": ["extended-thinking"],
            "pricing": { "inputCostPer1k": 0, "outputCostPer1k": 0 }
          }
        ]
      }
    }
  },
  "defaults": {
    "model": { "primary": "openai/gpt-5.4" },
    "workspace": "/<换成你的用户级目录>/.openclaw/workspace",
    "compaction": { "mode": "safeguard" },
    "thinkingDefault": "low",
    "timeoutSeconds": 1800,
    "maxConcurrent": 4,
    "subagents": { "maxConcurrent": 8 }
  }
}`

const openCodeConfigExample = computed(() =>
  JSON.stringify(
    {
      provider: {
        openai: {
          options: {
            baseURL: `${resolveGuideBaseUrl()}/v1`,
            apiKey: '<换成你的apikey>'
          },
          models: {
            'gpt-5.4@opencode-low': {},
            'gpt-5.4@opencode-medium': {},
            'gpt-5.4@opencode-high': {},
            'gpt-5.4@opencode-xhigh': {}
          }
        }
      },
      agent: {
        build: {
          options: {
            store: false
          }
        },
        plan: {
          options: {
            store: false
          }
        }
      },
      $schema: 'https://opencode.ai/config.json'
    },
    null,
    2
  )
)

const faqs = [
  {
    q: '兑换后额度没有增加怎么办？',
    a: '订阅套餐不加余额，使用 API 时仅消耗订阅套餐的用量，不消耗账户余额。您可在「我的订阅」处查看剩余额度。'
  },
  {
    q: '为什么 5.4 模型显示不出来？',
    a: '这是因为在 API 模式下 Codex 隐藏了 5.4 模型的显示，实际调用到的模型以配置文件为准。改了配置文件后不要在 Codex 里面手动修改 model，否则需要重新编辑配置文件的 model 字段改回 5.4 模型。\n\n也可以对 Codex 说「请你修改用户级目录下的 .codex 文件夹的 config.toml 文件，我需要用 gpt-5.4，推理强度设置为 medium。」（两种改法均需要重启 Codex 生效）'
  }
]

// --- Methods ---

function isValidSection(id: string) {
  return sections.some((section) => section.id === id)
}

function setActiveSection(id: string) {
  if (!isValidSection(id)) return
  activeSection.value = id
  if (window.location.hash !== `#${id}`) {
    window.history.replaceState(null, '', `#${id}`)
  }
}

function resolveGuideBaseUrl() {
  const configured = appStore.cachedPublicSettings?.api_base_url?.trim()
  if (configured) {
    return configured.replace(/\/+$/, '')
  }
  return window.location.origin.replace(/\/+$/, '')
}

function goToRedeem() {
  void router.push('/redeem')
}

function goToKeys() {
  void router.push('/keys')
}

onMounted(() => {
  const hashSection = window.location.hash.replace(/^#/, '')
  if (isValidSection(hashSection)) {
    activeSection.value = hashSection
  }

  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
})
</script>
