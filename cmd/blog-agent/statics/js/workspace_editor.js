// 编辑页共享状态：快捷保存、未保存保护、准确反馈与任务进展关联。
(() => {
    'use strict';
    const isNew = document.documentElement.dataset.page === 'markdown-editor';
    const textarea = document.getElementById(isNew ? 'editor' : 'editor-inner');
    const save = document.getElementById(isNew ? 'btn-save' : 'editor-button');
    if (!textarea || !save) return;
    const params = new URLSearchParams(location.search);
    const status = document.createElement('span'); status.className='workspace-save-status'; status.setAttribute('role','status'); save.after(status);
    const actions=document.createElement('div'); actions.className='workspace-editor-actions';
    const returnLink=document.createElement('a'); returnLink.className='workspace-action'; returnLink.textContent='返回来源'; returnLink.href=Workspace.localURL(params.get('return')||document.referrer);
    const view=document.createElement('a'); view.className='workspace-action'; view.textContent='查看文章'; view.hidden=true;
    actions.append(returnLink,view); save.parentElement.after(actions);
    // 返回刚才的列表或搜索历史项，复用其分页和滚动状态。
    returnLink.addEventListener('click',event=>{
        if(!event.ctrlKey&&!event.metaKey&&!event.shiftKey&&document.referrer&&history.length>1&&Workspace.localURL(document.referrer)===Workspace.localURL(returnLink.href)) {event.preventDefault();history.back();}
    });
    let context={}, saving=false, submitted='', baseline='', pending=null, linking=false;
    const account=document.documentElement.dataset.viewer;
    const draft=params.get('draft');
    const draftKey=draft?'workspace-progress-draft:'+draft:'';
    const pendingKey=title=>'workspace-progress:'+JSON.stringify([account,title]);
    const articleURL=title=>'/get?blogname='+encodeURIComponent(title);
    function storePending(link) {
        try {
            sessionStorage.setItem(pendingKey(link.title),JSON.stringify(link));
            if(draftKey)sessionStorage.setItem(draftKey,JSON.stringify({account,title:link.title}));
        } catch {}
    }
    function restorePending() {
        if(!account)return null;
        try {
            let title=textarea.dataset.blogname;
            if(isNew && draftKey) {
                const saved=JSON.parse(sessionStorage.getItem(draftKey));
                if(saved?.account===account)title=saved.title;
            }
            return title?JSON.parse(sessionStorage.getItem(pendingKey(title))):null;
        } catch {return null;}
    }
    function setArticleLink(title) {view.href=articleURL(title);view.hidden=false;}
    // 只比较编辑字段；查询面板中的输入不会触发未保存提醒。
    function snapshot() {
        return JSON.stringify([textarea.value,...Array.from(document.querySelectorAll('#title,#tags,#encrypt,#encrypt-password,[name=base_auth_type],#diary_permission,#encrypt_permission')).map(el=>el.type==='radio'||el.type==='checkbox'?el.checked:el.value??el.textContent)]);
    }
    // 更新提示时保留正在保存状态；请求期间继续输入仍算未保存。
    function refresh() { if(!saving)status.textContent=snapshot()===baseline?'已保存':'有未保存的修改'; }
    baseline=snapshot(); status.textContent=isNew?'尚未保存':'已保存';
    pending=restorePending();
    if(pending) {
        returnLink.href=Workspace.localURL(pending.returnTo||returnLink.href);
        setArticleLink(pending.title);
        showRetry();
        // 新建页只恢复已保存文章的待关联状态，不重新提交空白表单。
        if(isNew) {
            const title=document.getElementById('title');
            title.value=pending.title; title.readOnly=true;
            textarea.readOnly=true; save.disabled=true;
            return;
        }
    }
    if(isNew && draft) {
        try {
            const raw=sessionStorage.getItem('workspace-compose:'+draft); sessionStorage.removeItem('workspace-compose:'+draft);
            const data=raw?JSON.parse(raw):null;
            if(data && (!data.account || data.account===account) && Date.now()-data.created<30*60*1000) {
                document.getElementById('title').value=data.title||''; textarea.value=data.content||''; context=data.context||{};
                returnLink.href=Workspace.localURL(context.returnTo||returnLink.href); textarea.dispatchEvent(new Event('input',{bubbles:true})); refresh();
            }
        } catch { status.textContent='草稿暂存不可用，请重新从来源打开。'; }
    }
    document.addEventListener('input',refresh); document.addEventListener('change',refresh);
    window.addEventListener('beforeunload',event=>{if(snapshot()!==baseline||saving){event.preventDefault();event.returnValue='';}});
    document.addEventListener('keydown',event=>{if(!document.querySelector('dialog[open]')&&(event.ctrlKey||event.metaKey)&&event.key.toLowerCase()==='s'){event.preventDefault();if(!saving)save.click();}});
    // 提交时锁定按钮并记录准确快照，不把提交之后的输入标记成已保存。
    function begin() { if(saving)return false; saving=true; submitted=snapshot(); save.disabled=true; status.textContent='正在保存…'; return true; }
    // 保存失败时恢复按钮并保留编辑内容。
    function fail() { saving=false;save.disabled=false;status.textContent='保存失败，内容已保留，请重试。'; }
    function showRetry() {
        status.textContent='博客已保存，任务关联失败。';
        let retry=actions.querySelector('[data-retry-link]');
        if(!retry) {
            retry=document.createElement('button');retry.type='button';retry.className='workspace-action';
            retry.dataset.retryLink='';retry.textContent='重试关联任务';retry.onclick=linkProgress;
            actions.append(retry);
        }
        retry.disabled=false;
    }
    // 只重试关联。发请求前记录待办，收到成功响应后才清除。
    async function linkProgress() {
        if(!pending||linking)return;
        linking=true;
        const {title,level,period,task}=pending;
        const retry=actions.querySelector('[data-retry-link]');
        if(retry)retry.disabled=true;
        status.textContent='博客已保存，正在关联任务…';
        try {
            await Workspace.request('/api/goal/task/note',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({level,period,task_id:task,content:'进展博客：'+location.origin+articleURL(title),progress_blog:{account,title}})});
            try {
                sessionStorage.removeItem(pendingKey(title));
                if(pending.draftKey)sessionStorage.removeItem(pending.draftKey);
            } catch {}
            pending=null;
            status.textContent=(isNew&&save.disabled)||snapshot()===baseline?'博客已保存，已关联任务':'进展已关联，仍有未保存修改';
            retry?.remove();
        } catch {showRetry();}
        finally {linking=false;}
    }
    // 使用服务端实际标题更新保存基线和查看地址。
    function success(savedTitle, requestedTitle) {
        if(isNew && savedTitle) {
            const data=JSON.parse(submitted); data[1]=savedTitle; submitted=JSON.stringify(data);
            const field=document.getElementById('title'); if(field.value.trim()===requestedTitle)field.value=savedTitle;
        }
        saving=false;save.disabled=false;baseline=submitted;refresh();
        const title=document.getElementById('title');
        const actualTitle=isNew?(savedTitle||title.value.trim()):textarea.dataset.blogname;
        setArticleLink(actualTitle);
        if(!pending && account && context.task && actualTitle) {
            pending={title:actualTitle,level:context.level,period:context.period,task:context.task,returnTo:context.returnTo,draftKey};
            context={};
            storePending(pending);
            linkProgress();
        } else if(pending && !linking) showRetry();
    }
    window.WorkspaceEditor={begin,fail,success,refresh};
    // 编辑深链直接进入正文，移动端默认单栏。
    if(!isNew && params.get('edit')==='1') {
        if(innerWidth<=768) { if(typeof onEditor==='function')onEditor(); }
        else document.querySelector('[data-view="editor-only"]')?.click();
        textarea.focus();
    }
    if(!isNew) {
        const edit=document.createElement('button');edit.type='button';edit.className='workspace-action';edit.textContent='编辑正文';edit.onclick=()=>{if(innerWidth<=768){if(!document.querySelector('.editor-container')?.classList.contains('edit-mode'))onEditor();}else document.querySelector('[data-view="editor-only"]')?.click();textarea.focus();};actions.prepend(edit);
    }
    if(isNew) {
        let preference='';try{preference=localStorage.getItem('workspaceEditorView')||'';}catch{}
        if(!draft&&!document.getElementById('title').value)document.getElementById('title').focus();
        const mode=['editor-only','split','preview-only'].includes(preference)?preference:innerWidth<=768?'editor-only':'split';
        document.querySelector(`[data-view="${mode}"]`)?.click();
        document.querySelectorAll('[data-view]').forEach(button=>button.addEventListener('click',()=>{try{localStorage.setItem('workspaceEditorView',button.dataset.view);}catch{}}));
        const summary=document.querySelector('.access-panel summary small');
        // 折叠状态直接显示实际权限，减少展开确认。
        function permissions() {if(summary)summary.textContent=[document.querySelector('[name=base_auth_type]:checked')?.value==='public'?'公开':'私有',document.getElementById('diary_permission').checked?'日记验证':'',document.getElementById('encrypt_permission').checked?'加密':''].filter(Boolean).join(' · ');}
        document.querySelector('.access-panel')?.addEventListener('change',permissions);permissions();
    }
})();
