// 从首页显式提问只消费一次，刷新、后退和打开旧地址不会重复调用模型。
(() => {
    'use strict';
    const page=document.getElementById('askPage');
    const chat=new URLSearchParams(location.search).get('chat') || 'default';
    const dialogue=Workspace.createChat(document.getElementById('askChat'),{chat});
    let question=page.dataset.query || '';
    if (chat!=='default') {
        try {
            const key='workspace-question:'+chat;
            const intent=JSON.parse(sessionStorage.getItem(key));
            sessionStorage.removeItem(key);
            if (intent && (!intent.account || intent.account===document.documentElement.dataset.viewer) && Date.now()-intent.created<60000) {
                dialogue.ask({question:intent.query});
                return;
            }
        } catch { /* 无会话存储时仍可手动输入。 */ }
    }
    dialogue.input.value=question;
    dialogue.input.focus();
})();
