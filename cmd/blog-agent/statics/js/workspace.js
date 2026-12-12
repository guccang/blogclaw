// 全站工作台：统一导航、搜索面板和跨页面内容入口。
(() => {
    'use strict';
    const page = document.documentElement.dataset.page;
    const homeNav = document.querySelector('[data-main-nav]');
    const nav = homeNav || document.createElement('header');
    if (!homeNav) {
        nav.className = 'workspace-nav';
        nav.innerHTML = `<a class="workspace-brand" href="/main" aria-label="工作台首页">G<span>工作台</span></a>
        <nav aria-label="主导航"><a href="/link" data-section="blog">博客</a><a href="/goal" data-section="goal">目标</a>
        <button type="button" data-search>搜索 <kbd>Ctrl K</kbd></button></nav>
        <a class="workspace-write" href="/editor">＋ 写博客</a>
        <details class="workspace-more"><summary>更多</summary><div><a href="/ask">问 AI</a><a href="/reading">读书</a><a href="/exercise">锻炼</a><a href="/products">产品库</a><a href="/clipboard">内贴板</a><a href="/tools">实用工具</a><a href="/insights">使用洞察</a><a href="/account">账户</a><a href="/config">设置</a></div></details>`;
        document.body.prepend(nav);
    }
    document.body.classList.add('has-workspace-nav');
    const section = location.pathname.startsWith('/goal') ? 'goal' : ['link','get','markdown-editor'].includes(page) ? 'blog' : '';
    nav.querySelector(`[data-section="${section}"]`)?.setAttribute('aria-current', 'page');
    // 保留具有页面操作的原工具栏，仅替换纯导航栏。
    document.querySelectorAll('.main-header,.library-header,.query-header,.goal-header,.goal-page-header,.product-header,.clipboard-header').forEach(item => item.hidden = true);
    const dialog = document.createElement('dialog');
    dialog.className = 'workspace-dialog';
    dialog.setAttribute('aria-label', '搜索博客和目标');
    dialog.innerHTML = `<form class="workspace-search-form"><label for="workspaceSearchInput">搜索博客、目标和任务</label><div class="workspace-row"><input id="workspaceSearchInput" type="search" maxlength="120" autocomplete="off" placeholder="输入标题、关键词或任务名称"><button type="submit">搜索</button><button type="button" data-ask title="Ctrl / ⌘ Enter">问 AI</button><button type="button" data-close aria-label="关闭搜索">关闭</button></div></form><div class="workspace-search-results" aria-live="polite"><p>输入关键词查找内容，也可以直接进入：</p><a href="/link">最近博客</a><a href="/goal">今日目标</a></div>`;
    if (!homeNav) document.body.append(dialog);
    const input = homeNav ? document.getElementById('workspaceQuery') : dialog.querySelector('input');
    const results = homeNav ? document.getElementById('workbenchSuggestions') : dialog.querySelector('.workspace-search-results');
    const more = nav.querySelector('.workspace-more');
    let timer, controller, generation = 0;
    // 用一次性参数传递显式提问，刷新页面或打开旧链接不会重复调用模型。
    function askAI(value) {
        const query=value.trim();
        if (!query) { location.assign('/ask'); return; }
        try {
            const id=token();
            sessionStorage.setItem('workspace-question:'+id,JSON.stringify({query,created:Date.now(),account:document.documentElement.dataset.viewer}));
            location.assign('/ask?chat='+id);
        } catch { location.assign('/ask?q='+encodeURIComponent(query)); }
    }
    // 普通搜索保持本地检索，只有显式快捷键和按钮才发起问答。
    input.addEventListener('keydown',event=>{
        if (!event.isComposing && event.key==='Enter' && (event.ctrlKey || event.metaKey)) {
            event.preventDefault();askAI(input.value);
        }
    });
    dialog.querySelector('[data-ask]').onclick=()=>askAI(input.value);
    // 原生对话框负责焦点限制，关闭时恢复到打开位置。
    function openSearch() { if (document.querySelector('dialog[open]') && !dialog.open) return; if (!homeNav && !dialog.open) dialog.showModal(); input.focus(); }
    nav.querySelector('[data-search]')?.addEventListener('click', openSearch);
    dialog.querySelector('[data-close]').addEventListener('click', () => dialog.close());
    dialog.addEventListener('click', event => { if (event.target === dialog) dialog.close(); });
    document.addEventListener('keydown', event => {
        if (event.key === 'Escape' && dialog.open) { event.preventDefault(); dialog.close(); return; }
        if (event.key === 'Escape' && more.open) { more.open = false; more.querySelector('summary').focus(); return; }
        if (event.key === 'Escape' && homeNav && !results.hidden) { event.preventDefault(); hideSuggestions(); input.focus(); return; }
        if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') { event.preventDefault(); openSearch(); }
    });
    function hideSuggestions() {
        clearTimeout(timer); controller?.abort(); generation++;
        results.hidden = true;
    }
    document.addEventListener('click', event => {
        if (!more.contains(event.target)) more.open = false;
        if (homeNav && !results.contains(event.target) && !input.form.contains(event.target)) hideSuggestions();
    });
    dialog.querySelector('form').addEventListener('submit', event => { event.preventDefault(); if (input.value.trim()) location.assign('/search?match=' + encodeURIComponent(input.value.trim())); });
    // 中断旧请求，防止较慢的结果覆盖新查询。
    input.addEventListener('input', () => {
        clearTimeout(timer); controller?.abort(); generation++;
        const query = input.value.trim();
        if (!query) {
            if (homeNav) hideSuggestions();
            else results.textContent = '输入关键词搜索博客、目标和任务。';
            return;
        }
        results.hidden = false;
        results.textContent = '正在搜索…';
        const version = generation;
        timer = setTimeout(async () => {
            controller = new AbortController();
            const settled = await Promise.allSettled([
                request('/api/blogs/fts?q=' + encodeURIComponent(query) + '&limit=5', { signal: controller.signal }),
                request('/api/goals/search?q=' + encodeURIComponent(query) + '&limit=5', { signal: controller.signal })
            ]);
            if (version !== generation) return;
            results.replaceChildren();
            settled.forEach((result, index) => {
                const heading = document.createElement('h3'); heading.textContent = index ? '目标与任务' : '博客'; results.append(heading);
                if (result.status !== 'fulfilled') { const error = document.createElement('p'); error.textContent = '暂时无法搜索，请重试。'; results.append(error); return; }
                const items = (result.value.items || []).filter(item => index || !item.title.startsWith('目标_'));
                if (!items.length) { const empty = document.createElement('p'); empty.textContent = '没有匹配内容'; results.append(empty); }
                items.forEach(item => { const a = document.createElement('a'); a.href = item.url; a.textContent = item.title; results.append(a); });
            });
            const all = document.createElement('a'); all.href = '/search?match=' + encodeURIComponent(query); all.textContent = '查看全部结果'; results.append(all);
        }, 250);
    });
    // 最近博客同时提供继续阅读与编辑，避免先进入正文再寻找编辑入口。
    document.querySelectorAll('.recent-card').forEach(card=>{
        const url=new URL(card.href,location.origin);if(url.pathname!=='/get')return;
        const wrapper=document.createElement('div');wrapper.className='workspace-recent-item';card.before(wrapper);wrapper.append(card);
        const actions=document.createElement('div');actions.className='workspace-card-actions';
        const edit=document.createElement('a');url.searchParams.set('edit','1');url.searchParams.set('return','/main');edit.href=url.pathname+url.search;
        if(homeNav) {
            edit.setAttribute('aria-label','继续编辑：'+(card.querySelector('strong')?.textContent || '文章'));
            edit.title='继续编辑';
            edit.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m5 16-1 4 4-1L20 7l-3-3L5 16Zm9-9 3 3"/></svg>';
        } else edit.textContent='继续编辑';
        actions.append(edit);wrapper.append(actions);
    });
    // 统一请求错误，业务失败不能作为保存成功处理。
    async function request(url, options = {}) {
        const response = await fetch(url, { credentials: 'same-origin', ...options });
        if (!response.ok || response.redirected) throw new Error(response.status === 401 || response.redirected ? '登录已过期，请重新登录' : '请求失败，请重试');
        const data = await response.json();
        if (data.success === false) throw new Error(data.message || '操作失败');
        return data;
    }
    // 仅接受同站返回地址，避免由查询参数跳转到外部站点。
    function localURL(value, fallback = '/link') {
        if (!value) return fallback;
        try { const url = new URL(value, location.origin); return url.origin === location.origin ? url.pathname + url.search + url.hash : fallback; } catch { return fallback; }
    }
    // 局域网 HTTP 不一定支持 randomUUID，使用浏览器随机数保持草稿键独立。
    function token() {
        return crypto.randomUUID?.() || Array.from(crypto.getRandomValues(new Uint8Array(16)),v=>v.toString(16).padStart(2,'0')).join('');
    }
    // 上游错误不回显供应商的地址或请求参数，停止时直接取消请求。
    async function ai(path,payload,signal) {
        const response=await fetch(path,{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:JSON.stringify({...payload,viewer:document.documentElement.dataset.viewer}),signal});
        if (response.status===401 || response.redirected) throw new Error('登录已过期，请重新登录。');
        if (response.status===403) throw new Error('当前账户或文章不允许此操作，请刷新页面。');
        if (response.status===400 || response.status===413) throw new Error('请检查输入内容，或缩短文字后重试。');
        if (!response.ok) throw new Error('未能生成，请重试或在设置中检查 AI 模型。');
        return response.json();
    }
    // 模型输出进入 Markdown 编辑器前转义原始 HTML 和自动加载的外部资源。
    function draftText(value) {
        return value.replace(/</g,'&lt;').replace(/!\[/g,'\\![').replace(/\]\s*\(\s*(?:javascript|data|vbscript):/gi,'](');
    }
    // 内容仅保存在当前标签页的短期草稿中，读取后立即移除。
    function compose(title, content, context = {}) {
        const id = token();
        try { sessionStorage.setItem('workspace-compose:' + id, JSON.stringify({ title, content, context, created: Date.now(), account:document.documentElement.dataset.viewer })); }
        catch { alert('浏览器无法暂存内容，请允许会话存储后重试。'); return; }
        location.assign('/editor?draft=' + encodeURIComponent(id));
    }
    // 把主题切换放进更多菜单，避免原悬浮入口遮住导航操作。
    document.addEventListener('DOMContentLoaded', () => {
        const picker=document.querySelector('.ui-theme-picker'); if(picker)nav.querySelector('.workspace-more>div').append(picker);
    });
    window.Workspace = { request, localURL, compose, openSearch, askAI, ai, draftText, token };
})();
