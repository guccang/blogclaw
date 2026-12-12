// 写作建议先预览，采用时只替换发起请求时选中的范围，不自动保存。
(() => {
    'use strict';
    const editor=document.getElementById('editor') || document.getElementById('editor-inner');
    const launch=document.getElementById('aiWrite');
    if (!launch || !editor || !document.documentElement.dataset.viewer) return;
    const dialog=document.createElement('dialog');
    dialog.className='workspace-dialog ai-writer';
    dialog.setAttribute('aria-label','AI 写作建议');
    dialog.innerHTML=`<header><h2>AI 写作</h2><button type="button" data-close>关闭</button></header>
        <p data-context></p>
        <div class="workspace-row"><button data-action="polish">润色</button><button data-action="continue">续写</button><button data-action="structure">整理结构</button></div>
        <div role="status"></div>
        <button type="button" data-stop hidden>停止</button>
        <section hidden>
            <label>建议内容<textarea rows="9"></textarea></label>
            <button type="button" data-apply>采用</button>
        </section>`;
    document.body.append(dialog);
    const status=dialog.querySelector('[role=status]'), preview=dialog.querySelector('section');
    const content=dialog.querySelector('textarea'), apply=dialog.querySelector('[data-apply]');
    const stop=dialog.querySelector('[data-stop]'), actions=dialog.querySelectorAll('[data-action]');
    let whole, start, end, text, controller, mode;
    // 新建与现有文章均尊重日记和加密开关。
    function protectedContent() {
        return editor.readOnly || ['diary_permission','encrypt_permission'].some(id=>document.getElementById(id)?.checked);
    }
    // 校验范围后再允许发起请求，避免悄悄截断长文并替换全文。
    function sync() {
        launch.hidden=protectedContent();
        if (launch.hidden && dialog.open) dialog.close();
    }
    document.addEventListener('change',sync);sync();
    // 等待过程中禁止重复点击和误采用旧建议。
    function busy(value) {
        stop.hidden=!value;
        apply.disabled=value;
        actions.forEach(b=>b.disabled=value || !text.trim() || text.length>12000);
    }
    launch.onclick=()=>{
        if (protectedContent()) return;
        whole=editor.value;
        start=editor.selectionStart;end=editor.selectionEnd;
        const selected=start!==end;
        if (!selected) {start=0;end=whole.length;}
        text=whole.slice(start,end);
        preview.hidden=true;
        status.textContent=!text.trim()?'先输入正文，再使用写作助手。':text.length>12000?'内容过长，请选取不超过 12000 字的片段。':'';
        dialog.querySelector('[data-context]').textContent='选择操作后，将把'+(selected?'选中的 '+text.length+' 字':'当前全文（'+text.length+' 字）')+'发送给已配置的模型。采用前不会修改原文。';
        busy(false);dialog.showModal();
    };
    actions.forEach(b=>b.onclick=async()=>{
        if (controller || protectedContent()) return;
        const job=new AbortController();
        controller=job;busy(true);
        status.textContent='正在'+b.textContent+'…';
        try {
            const result=await Workspace.ai('/api/pi/write',{text,action:b.dataset.action,article:editor.dataset.blogname||''},job.signal);
            if (controller!==job) return;
            mode=b.dataset.action;
            content.value=Workspace.draftText(result.text);
            preview.hidden=false;
            status.textContent='';
            apply.textContent=mode==='continue'?'插入续写':(text===whole?'替换全文':'替换选中内容');
        } catch(error) {
            if (controller===job) status.textContent=job.signal.aborted?'已停止。':error.message;
        } finally {
            if (controller===job) {controller=null;busy(false);}
        }
    });
    stop.onclick=()=>controller?.abort();
    dialog.querySelector('[data-close]').onclick=()=>dialog.close();
    dialog.onclose=()=>{controller?.abort();controller=null;};
    apply.onclick=()=>{
        if (controller || protectedContent() || !content.value.trim()) return;
        if (editor.value!==whole) {status.textContent='原文已更新，请关闭后重新生成。';return;}
        const append=mode==='continue';
        editor.setRangeText((append?'\n\n':'')+content.value,append?end:start,end,'select');
        editor.dispatchEvent(new Event('input',{bubbles:true}));
        dialog.close();
        if (!editor.getClientRects().length) document.querySelector('[data-view="editor-only"]')?.click();
        editor.focus();
    };
})();
