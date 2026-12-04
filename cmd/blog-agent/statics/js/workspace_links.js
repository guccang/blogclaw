// 内容与目标的关联入口：保留来源链接，支持创建任务和补充进展。
(() => {
    'use strict';
    // 选择周期与任务后写入来源，不改变原内容。
    function linkToGoal(title,url,note='',allowComplete=false) {
        const dialog=document.createElement('dialog');dialog.className='workspace-dialog';dialog.setAttribute('aria-label','关联目标');
        dialog.innerHTML=`<h2>关联目标</h2><form><label>目标周期<div class="workspace-row"><select name="level" aria-label="目标层级"><option value="daily">日目标</option><option value="weekly">周目标</option><option value="monthly">月目标</option><option value="yearly">年目标</option></select><input name="period" aria-label="目标周期" placeholder="周期"><button type="button" data-load>加载</button></div></label><label>选择任务<select name="task"><option value="">新建任务</option></select></label><label data-title>任务标题<input name="title" maxlength="160" required></label><label data-complete hidden><input type="checkbox" name="complete"> 同时标记该任务已完成</label><p role="status"></p><div class="workspace-row"><button type="submit">确认关联</button><button type="button" data-close>取消</button></div></form>`;
        document.body.append(dialog);dialog.showModal();
        const form=dialog.querySelector('form'),status=dialog.querySelector('[role=status]'),fields=form.elements;
        fields.title.value=title;let goal=null,version=0,noteSaved=false;
        // 切换周期时使旧请求失效，防止关联错误目标。
        async function load(reset=false) {
            const current=++version;goal=null;noteSaved=false;fields.task.replaceChildren(new Option('新建任务',''));toggle();status.textContent='正在加载目标…';
            try {const data=await Workspace.request('/api/goal?'+new URLSearchParams({level:fields.level.value,period:reset?'':fields.period.value}));if(current!==version)return;goal=data.data;fields.period.value=goal.period;(goal.tasks||[]).filter(task=>task.status!=='cancelled').forEach(task=>fields.task.add(new Option(task.title,task.id)));status.textContent='选择已有任务，或新建一个任务。';}
            catch(error){if(current===version)status.textContent=error.message;}
        }
        // 已有任务只补充记录，新建任务才需要标题。
        function toggle(){noteSaved=false;dialog.querySelector('[data-title]').hidden=!!fields.task.value;fields.title.required=!fields.task.value;dialog.querySelector('[data-complete]').hidden=!allowComplete||!fields.task.value;fields.complete.checked=false;}
        fields.level.onchange=()=>load(true);fields.period.oninput=()=>{goal=null;version++;};fields.task.onchange=toggle;dialog.querySelector('[data-load]').onclick=()=>load();
        dialog.querySelector('[data-close]').onclick=()=>dialog.close();dialog.addEventListener('close',()=>dialog.remove());
        form.onsubmit=async event=>{
            event.preventDefault();if(!fields.task.value&&!fields.title.value.trim()){status.textContent='请输入任务标题';fields.title.focus();return;}if(!goal){status.textContent='请先加载目标周期。';return;}const submit=form.querySelector('[type=submit]');submit.disabled=true;
            const controls=[...form.querySelectorAll('input,select,[data-load]')];controls.forEach(control=>control.disabled=true);
            const content=[note,`来源：${title}\n${new URL(Workspace.localURL(url),location.origin).href}`].filter(Boolean).join('\n');
            try{
                if(fields.task.value){if(!noteSaved){await Workspace.request('/api/goal/task/note',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({level:goal.level,period:goal.period,task_id:fields.task.value,content})});noteSaved=true;}if(allowComplete&&fields.complete.checked)await WorkspaceTasks.setTaskStatus(goal,fields.task.value,'completed');}
                else{await Workspace.request('/api/goal/task',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({level:goal.level,period:goal.period,task:{title:fields.title.value.trim(),description:content,importance:3,status:'pending'}})});}
                status.textContent='已关联目标。';submit.hidden=true;const open=document.createElement('a');open.className='workspace-action';open.textContent='查看目标';open.href='/goal/manage?'+new URLSearchParams({level:goal.level,period:goal.period,view:'detail',task:fields.task.value});submit.after(open);dialog.querySelector('[data-close]').textContent='完成';
            }catch(error){status.textContent=error.message+'；输入内容已保留。';submit.disabled=false;controls.forEach(control=>control.disabled=false);}
        };
        load(true);
    }
    Workspace.linkToGoal=linkToGoal;
    if(document.documentElement.dataset.page==='get'){
        const button=document.createElement('button');button.type='button';button.className='workspace-action';button.textContent='关联目标';button.onclick=()=>linkToGoal(document.getElementById('title').textContent.trim(),location.pathname+location.search);document.querySelector('.workspace-editor-actions')?.append(button);
    }
    // 专项记录保存后，由用户主动选择同步目标。
    document.addEventListener('workspace:recorded',event=>{
        let button=document.getElementById('workspaceSyncRecord');if(!button){button=document.createElement('button');button.type='button';button.id='workspaceSyncRecord';button.className='workspace-action';event.detail.anchor.after(button);}button.textContent='同步到目标';button.onclick=()=>linkToGoal(event.detail.title,location.pathname+location.search,event.detail.note,true);
    });
})();
