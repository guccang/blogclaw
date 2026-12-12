// 阅读助手固定在当前文章范围，选中正文后可以单独请求解释。
(() => {
    'use strict';
    const toggle=document.getElementById('articleAssistantToggle');
    const panel=document.getElementById('articleAssistantPanel');
    if (!panel || !toggle) return;
    const actions=panel.querySelectorAll('[data-article-action]');
    const explain=panel.querySelector('[data-selection]');
    const quote=panel.querySelector('blockquote');
    let selection='';
    const chat=Workspace.createChat(panel.querySelector('[data-article-chat]'),{
        article:panel.dataset.title,
        onBusy:busy=>{actions.forEach(b=>b.disabled=busy);explain.disabled=busy;}
    });
    // 勾选额外保护后立即关闭助手，不再附带正文片段。
    function permissions() {
        toggle.hidden=['diary_permission','encrypt_permission'].some(id=>document.getElementById(id)?.checked);
        if (toggle.hidden && panel.open) panel.close();
    }
    document.addEventListener('change',permissions);
    permissions();
    // 只采集正文中的选区，不采集导航、侧栏或评论里的文本。
    function selectedText() {
        const sel=window.getSelection(), md=document.getElementById('md');
        if (sel && md?.contains(sel.anchorNode) && md.contains(sel.focusNode)) return sel.toString().trim().slice(0,2000);
        return '';
    }
    toggle.onpointerdown=()=>{selection=selectedText();};
    toggle.onclick=()=>{
        selection=selection || selectedText();
        quote.textContent=selection;
        quote.hidden=explain.hidden=!selection;
        panel.showModal();toggle.setAttribute('aria-expanded','true');
        if (selection) explain.focus(); else chat.input.focus();
    };
    panel.querySelector('[data-close]').onclick=()=>panel.close();
    panel.addEventListener('click',e=>{if(e.target===panel)panel.close();});
    panel.onclose=()=>{chat.cancel();selection='';toggle.setAttribute('aria-expanded','false');};
    actions.forEach(b=>b.onclick=()=>chat.ask({action:b.dataset.articleAction,question:b.textContent.trim()}));
    explain.onclick=()=>{
        quote.hidden=explain.hidden=true;
        chat.ask({question:'结合本文解释这段话',selection});
    };
})();
