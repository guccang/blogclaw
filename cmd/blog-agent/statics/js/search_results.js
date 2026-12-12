// 搜索博客与目标任务：独立分页，并在浏览器返回时恢复已加载数量。
(() => {
    'use strict';
    const page = document.getElementById('searchPage');
    const form = document.getElementById('searchPageForm');
    const input = document.getElementById('searchPageInput');
    const status = document.getElementById('searchPageStatus');
    const results = document.getElementById('searchResults');
    const more = document.getElementById('searchLoadMore');
    const query = (page.dataset.query || '').trim();
    let scope = new URLSearchParams(location.search).get('scope') || 'all';
    if (!['all','blog','goal'].includes(scope)) scope = 'all';
    let busy = false;
    const offsets = {blog:0,goal:0}, hasMore={blog:true,goal:true};
    const tabs = document.createElement('div'); tabs.className='workspace-editor-actions';
    [['all','全部'],['blog','博客'],['goal','目标任务']].forEach(([key,label]) => {
        const button=document.createElement('button'); button.type='button'; button.className='workspace-action'; button.textContent=label; button.setAttribute('aria-pressed',String(scope===key));
        button.addEventListener('click',()=>location.assign('/search?'+new URLSearchParams({match:input.value.trim(),scope:key}))); tabs.append(button);
    });
    // 原地总结当前筛选结果，普通搜索和打开页面都不触发模型。
    const panel=document.createElement('section');
    panel.className='ai-results';panel.hidden=true;
    const ask=document.createElement('button'), summarize=document.createElement('button');
    ask.type=summarize.type='button';
    ask.className=summarize.className='workspace-action';
    ask.textContent='问 AI';summarize.textContent='总结结果';
    tabs.append(ask,summarize);form.after(tabs,panel);
    let chat;
    // 只有结果摘要会附上本次搜索的关键词和筛选范围。
    function openAI(summary) {
        if (!query || input.value.trim()!==query) {Workspace.askAI(input.value);return;}
        if (!chat) chat=Workspace.createChat(panel,{search:query,scope,onBusy:value=>{ask.disabled=summarize.disabled=value;}});
        panel.hidden=false;
        if (summary) chat.ask({question:'总结「'+query+'」的搜索结果，提炼共同点和可行动的建议。'});
        else chat.ask({question:query});
    }
    ask.onclick=()=>openAI(false);
    summarize.onclick=()=>openAI(true);
    summarize.hidden=!query;
    input.addEventListener('input',()=>{summarize.hidden=!query || input.value.trim()!==query;});
    input.addEventListener('keydown',event=>{
        if (!event.isComposing && event.key==='Enter' && (event.ctrlKey || event.metaKey)) {
            event.preventDefault();
            openAI(false);
        }
    });
    // 结果标题与摘要使用文本节点，服务端高亮标签不会执行 HTML。
    function render(item,kind) {
        const row=document.createElement('article'); row.className='workspace-search-item';
        const link=document.createElement('a'); link.className='search-result'; link.href=item.url;
        const title=document.createElement('strong'); title.textContent=item.title;
        const snippet=document.createElement('p');
        // 只允许搜索高亮标记，其他内容始终作为纯文本插入。
        String(item.snippet||'').split(/(<mark>[\s\S]*?<\/mark>)/g).forEach(part=>{
            if(part.startsWith('<mark>')&&part.endsWith('</mark>')){const mark=document.createElement('mark');mark.textContent=part.slice(6,-7);snippet.append(mark);}else snippet.append(document.createTextNode(part));
        });
        const meta=document.createElement('small'); meta.textContent=kind==='blog'?'博客':`${item.kind==='task'?'任务':'目标'} · ${item.period} · ${{completed:'已完成',pending:'待办',in_progress:'进行中',cancelled:'已取消',active:'进行中'}[item.status]||item.status}`;
        link.append(meta,title,snippet); row.append(link);
        if(kind==='blog' && new URL(item.url,location.origin).pathname==='/get') { const edit=document.createElement('a'); const url=new URL(item.url,location.origin); url.searchParams.set('edit','1'); url.searchParams.set('return',location.pathname+location.search); edit.href=url.pathname+url.search; edit.className='workspace-action'; edit.textContent='编辑博客'; row.append(edit); }
        results.append(row);
    }
    // 两类请求分别失败分别提示，博客服务失败不会隐藏目标结果。
    async function load() {
        if(busy||!query)return; busy=true; more.disabled=true; status.textContent='正在搜索…';
        const kinds=scope==='all'?['blog','goal']:[scope]; let failed=false;
        await Promise.all(kinds.map(async kind=>{
            if(!hasMore[kind])return;
            try {
                const endpoint=kind==='blog'?'/api/blogs/fts':'/api/goals/search';
                const response=await fetch(endpoint+'?'+new URLSearchParams({q:query,limit:20,offset:offsets[kind]}),{credentials:'same-origin'});
                if(!response.ok)throw new Error(); const data=await response.json();
                (data.items||[]).filter(item=>kind!=='blog'||!item.title.startsWith('目标_')).forEach(item=>render(item,kind)); offsets[kind]=data.next_offset??offsets[kind]+(data.items||[]).length; hasMore[kind]=!!data.has_more;
            } catch { failed=true; }
        }));
        const count=results.querySelectorAll('article').length;
        status.textContent=failed?'部分结果加载失败，点击下方按钮重试。':count?`已显示 ${count} 条结果`:'没有匹配内容。博客搜索不包含加密和日记正文，可更换关键词。';
        more.hidden=!failed&&!kinds.some(kind=>hasMore[kind]); more.disabled=false; more.textContent=failed?'重试加载':'加载更多结果'; busy=false;
        history.replaceState({...history.state,searchLoaded:{...offsets}},'');
    }
    form.addEventListener('submit',event=>{event.preventDefault();const value=input.value.trim();if(value)location.assign('/search?'+new URLSearchParams({match:value,scope}));else input.focus();});
    more.addEventListener('click',load);
    const restore=history.state?.searchLoaded;
    // 浏览器重新创建页面时，按之前的分页量重新取数，不持久化正文。
    async function initialize() { if(!query){status.textContent='输入关键词搜索博客、目标和任务。';input.focus();return;} await load(); while(restore && ((hasMore.blog&&offsets.blog<(restore.blog||0))||(hasMore.goal&&offsets.goal<(restore.goal||0)))) {const before=offsets.blog+offsets.goal;await load();if(before===offsets.blog+offsets.goal)break;} if(history.state?.searchY)scrollTo(0,history.state.searchY); }
    window.addEventListener('pagehide',()=>history.replaceState({...history.state,searchY:scrollY},''));
    initialize();
})();
