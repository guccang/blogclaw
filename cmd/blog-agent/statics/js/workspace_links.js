// 用同一份日期清单关联博客、运动记录和 AI 建议，用户确认才会保存。
(() => {
    'use strict';
    // 日期变化时重新加载任务，记录原标识以支持已改期和历史任务。
    function linkToGoal(title, url, note='', allowComplete=false, ai=false) {
        const dialog=document.createElement('dialog');
        dialog.className='workspace-dialog workspace-link-dialog';
        dialog.setAttribute('aria-label',ai?'转为任务':'关联目标');
        dialog.innerHTML=`<h2>${ai?'转为任务':'关联目标'}</h2><form>
            <label>安排日期<input type="date" name="date" required></label>
            <label data-picker>选择任务<select name="task"><option value="">新建任务</option></select></label>
            <div data-create>
                <label>任务名称<input name="title" maxlength="160" required></label>
                <div class="workspace-row"><label>开始<input type="time" name="start"></label><label>结束<input type="time" name="end"></label></div>
                <label data-description>说明<textarea name="description" rows="4"></textarea></label>
            </div>
            <label data-complete hidden><input type="checkbox" name="complete"> 同时标记已完成</label>
            <p role="status"></p><div class="workspace-row"><button type="submit">${ai?'确认添加':'确认关联'}</button><button type="button" data-close>取消</button></div>
        </form>`;
        document.body.append(dialog);
        const form=dialog.querySelector('form'),status=form.querySelector('[role=status]'),fields=form.elements;
        const submit=form.querySelector('[type=submit]'),close=form.querySelector('[data-close]');
        fields.title.value=title.slice(0,160);
        fields.date.value=WorkspaceTasks.localDay();
        fields.description.value=note;
        dialog.querySelector('[data-picker]').hidden=ai;
        dialog.querySelector('[data-description]').hidden=!ai;
        let tasks=[], version=0, noteSaved=false, saving=false;
        // 关联已有任务时仅追加记录。
        function toggle() {
            const existing=!!fields.task.value;
            noteSaved=false;
            dialog.querySelector('[data-create]').hidden=existing;
            fields.title.required=!existing;
            dialog.querySelector('[data-complete]').hidden=!allowComplete||!existing;
            fields.complete.checked=false;
        }
        // 用户快速切换日期时忽略过期响应。
        async function load() {
            const current=++version;
            tasks=[];
            fields.task.replaceChildren(new Option('新建任务',''));
            toggle();
            if (ai || !fields.date.value) return;
            status.textContent='正在加载安排…';
            submit.disabled=true;
            try {
                const data=await Workspace.request('/api/planner?date='+fields.date.value);
                if (current!==version) return;
                tasks=data.data.tasks;
                tasks.forEach((t,i)=>fields.task.add(new Option([WorkspaceTasks.timeLabel(t),t.title].join(' ').trim(),String(i))));
                status.textContent='';
                submit.disabled=false;
            } catch(error) {
                if (current!==version) return;
                status.textContent=error.message+' ';
                const retry=document.createElement('button');retry.type='button';retry.textContent='重试';retry.onclick=load;
                status.append(retry);
            }
        }
        fields.date.onchange=load;
        fields.task.onchange=toggle;
        close.onclick=()=>dialog.close();
        dialog.oncancel=event=>{if(saving)event.preventDefault();};
        dialog.onclose=()=>dialog.remove();
        form.onsubmit=async event=>{
            event.preventDefault();
            if (submit.disabled || saving || submit.hidden) return;
            let task=tasks[fields.task.value];
            const content=ai ? fields.description.value : [note,'来源：'+title+'\n'+new URL(Workspace.localURL(url),location.origin).href].filter(Boolean).join('\n');
            const controls=[...form.querySelectorAll('input,select,textarea,button')];
            saving=true;
            controls.forEach(c=>c.disabled=true);
            try {
                if (task) {
                    if (!noteSaved) {
                        await Workspace.request('/api/goal/task/note',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({level:task.level,period:task.period,task_id:task.id,content})});
                        noteSaved=true;
                    }
                    if (allowComplete && fields.complete.checked) await WorkspaceTasks.setTaskStatus(task,task.id,'completed');
                } else {
                    const draft={title:fields.title.value.trim(),description:content,start:fields.start.value,end:fields.end.value};
                    [task]=await WorkspaceTasks.change({action:'add',date:fields.date.value,drafts:[draft]});
                }
                status.textContent=ai?'任务已添加。':'已关联目标。';
                submit.hidden=true;
                const open=document.createElement('a');
                open.className='workspace-action';open.textContent='查看任务';open.href=WorkspaceTasks.goalURL(task,task);
                submit.after(open);close.textContent='完成';close.disabled=false;
            } catch(error) {
                status.textContent=error.message+' 输入内容已保留。';
                controls.forEach(c=>c.disabled=false);
            } finally {saving=false;}
        };
        dialog.showModal();
        if (ai) fields.title.focus();
        load();
    }
    Workspace.linkToGoal=linkToGoal;
    if (document.documentElement.dataset.page==='get') {
        const button=document.createElement('button');
        button.type='button';button.className='workspace-action';button.textContent='关联目标';
        button.onclick=()=>linkToGoal(document.getElementById('title').textContent.trim(),location.pathname+location.search);
        document.querySelector('.workspace-editor-actions')?.append(button);
    }
    // 专项记录保存后，由用户主动选择同步目标。
    document.addEventListener('workspace:recorded',event=>{
        let button=document.getElementById('workspaceSyncRecord');
        if(!button) {
            button=document.createElement('button');button.type='button';button.id='workspaceSyncRecord';
            button.className='workspace-action';event.detail.anchor.after(button);
        }
        button.textContent='同步到目标';
        button.onclick=()=>linkToGoal(event.detail.title,location.pathname+location.search,event.detail.note,true);
    });
})();
