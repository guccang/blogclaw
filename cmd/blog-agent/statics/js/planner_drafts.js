// AI 排期只产生可编辑草稿，确认时一次提交选中的任务。
(() => {
    'use strict';
    const dialog=document.getElementById('draftDialog');
    const prompt=document.getElementById('planPrompt');
    const form=document.getElementById('draftForm');
    const rows=document.getElementById('draftRows');
    const status=dialog.querySelector('[role=status]');
    const generate=prompt.querySelector('[type=submit]');
    const submit=form.querySelector('[type=submit]');
    const stop=document.getElementById('stopPlan');
    let date, controller, saving=false;
    // 一行对应一项建议，取消勾选时跳过输入校验。
    function draftRow(draft) {
        const row=document.createElement('div');
        row.className='draft-row';
        row.innerHTML=`<input type="checkbox" checked aria-label="加入此项">
            <input type="text" required maxlength="160" aria-label="建议任务">
            <input type="time" aria-label="建议开始"><input type="time" aria-label="建议结束">`;
        const [check,title,start,end]=row.children;
        title.value=draft.title;
        start.value=draft.start;
        end.value=draft.end;
        check.onchange=()=>{title.disabled=start.disabled=end.disabled=!check.checked;};
        return row;
    }
    // 不放弃上一次的可编辑内容，直至下一份草稿成功返回。
    function busy(value) {
        generate.disabled=submit.disabled=value;
        stop.hidden=!controller;
        prompt.elements.instruction.readOnly=value;
        dialog.querySelectorAll('[data-close]').forEach(b=>b.disabled=saving);
    }
    document.getElementById('planAI').onclick=()=>{
        const day=document.getElementById('planDate').value;
        if (date!==day) {
            date=day;
            prompt.reset(); rows.replaceChildren(); form.hidden=true;
            status.textContent='';generate.textContent='生成安排';
        }
        document.getElementById('draftTitle').textContent=date+' · AI 排期';
        submit.textContent=date===WorkspaceTasks.localDay()?'加入今日任务':'加入当天安排';
        dialog.showModal(); prompt.elements.instruction.focus();
    };
    // 概述只填入输入框，用户核对要求后再主动请求模型。
    document.addEventListener('planner:prefill',event=>{
        document.getElementById('planAI').click();
        prompt.elements.instruction.value=event.detail.text.slice(0,2000);
        status.textContent=event.detail.text.length>2000?'内容超过 2000 字，已填入前 2000 字，请核对。':'请核对内容，补充当天的时间限制。';
    });
    prompt.onsubmit=async event=>{
        event.preventDefault();
        const text=prompt.elements.instruction.value.trim();
        if (!text || saving || controller) return;
        const job=new AbortController();
        controller=job;
        busy(true);status.textContent='正在根据当天的空闲时段排期…';
        try {
            const result=await Workspace.ai('/api/pi/plan',{date,text},job.signal);
            if (controller!==job) return;
            if (!result.tasks.length) {status.textContent='没有可新增的任务，请调整要求后重试。';return;}
            rows.replaceChildren(...result.tasks.map(draftRow));
            form.hidden=false;
            status.textContent='勾选要添加的任务，可以直接修改名称和时间。';
            generate.textContent='重新生成';
        } catch (error) {
            if (controller===job) status.textContent=job.signal.aborted?'已停止，要求已保留。':error.message;
        } finally {
            if (controller===job) {controller=null;busy(false);}
        }
    };
    form.onsubmit=async event=>{
        event.preventDefault();
        if (saving || controller) return;
        const drafts=[];
        for (const row of rows.children) {
            const [check,title,start,end]=row.children;
            if (check.checked) drafts.push({title:title.value.trim(),start:start.value,end:end.value});
        }
        if (!drafts.length) {status.textContent='请至少勾选一项。';return;}
        saving=true;busy(true);
        try {
            await WorkspaceTasks.change({action:'add',date,drafts});
            document.dispatchEvent(new CustomEvent('planner:saved',{detail:{date}}));
            date=null;
            dialog.close();
        } catch(error) {status.textContent=error.message;}
        finally {saving=false;busy(false);}
    };
    stop.onclick=()=>controller?.abort();
    dialog.oncancel=event=>{if(saving)event.preventDefault();};
    dialog.onclose=()=>{controller?.abort();controller=null;busy(false);};
    dialog.querySelectorAll('[data-close]').forEach(b=>b.onclick=()=>{
        if (b.closest('#draftForm')) date=null;
        dialog.close();
    });
})();
