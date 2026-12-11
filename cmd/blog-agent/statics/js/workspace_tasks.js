// 今日任务在首页和目标页共用；沿用服务端排期与权限规则。
(() => {
    'use strict';
    const panels = document.querySelectorAll('[data-today-tasks]');
    // 目标和任务地址携带周期，搜索与写进展均可准确返回。
    function goalURL(goal, task) {
        const params = new URLSearchParams({ level:goal.level, period:goal.period, view:'detail' });
        if (task) params.set('task', task.id);
        return '/goal/manage?' + params;
    }
    // 快捷操作前重新读取任务，避免用首页旧快照覆盖详情中的修改。
    async function setTaskStatus(goal, taskID, status) {
        const current = await Workspace.request('/api/goal?' + new URLSearchParams({ level:goal.level, period:goal.period }));
        const task = current.data.tasks.find(item => item.id === taskID);
        if (!task) throw new Error('任务已不存在，请刷新');
        return Workspace.request('/api/goal/task/update', { method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify({level:goal.level,period:goal.period,task_id:taskID,task:{...task,status}}) });
    }
    // 把进展写成博客，保存后再将博客地址加入任务记录。
    function writeProgress(goal, task) {
        Workspace.compose(task.title + ' · 进展 ' + new Date().toLocaleString('sv-SE'), '\n\n[关联目标](' + goalURL(goal,task) + ')', { level:goal.level, period:goal.period, task:task.id, returnTo:goalURL(goal,task) });
    }
    window.WorkspaceTasks = { goalURL, setTaskStatus, writeProgress };
    panels.forEach(panel => {
        const home = document.documentElement.dataset.page === 'main';
        panel.classList.add('workspace-task-panel');
        panel.innerHTML = `<div class="workspace-task-heading"><h2>${home ? '今日任务' : '今日目标'}</h2><a href="/goal/manage?level=daily&view=detail">${home ? '管理目标' : '详细管理'}</a></div>${home ? '<div class="workbench-progress" hidden><span class="workbench-meter" aria-hidden="true"><i></i></span><span aria-live="polite"></span></div>' : ''}<div class="workspace-task-list"></div><form class="workspace-task-add"><input aria-label="添加今日任务" maxlength="160" required placeholder="今天要完成什么？"><button type="submit">添加任务</button></form><p class="workspace-feedback" role="status"></p>`;
        const list = panel.querySelector('.workspace-task-list');
        const progress = panel.querySelector('.workbench-progress');
        const form = panel.querySelector('form');
        const feedback = panel.querySelector('[role=status]');
        let goal, busy = false;
        // 从当前账户读取今天的任务；加载失败提供就地重试。
        async function load() {
            try {
                const body = await Workspace.request('/api/goal?level=daily'); goal = body.data;
                list.replaceChildren();
                const tasks = (goal.tasks || []).filter(task => task.status !== 'cancelled').sort((a,b) => Number(a.status === 'completed')-Number(b.status === 'completed') || (b.importance||3)-(a.importance||3));
                if (progress) {
                    const done = tasks.filter(task => task.status === 'completed').length;
                    progress.hidden = !tasks.length;
                    progress.querySelector('i').style.width = (tasks.length ? done / tasks.length * 100 : 0) + '%';
                    progress.lastElementChild.textContent = '已完成 ' + done + ' / ' + tasks.length;
                }
                if (!tasks.length) list.textContent = '今天还没有任务，在下方写下第一件事。';
                tasks.forEach(task => {
                    const row = document.createElement('div'); row.className = 'workspace-task' + (task.status === 'completed' ? ' is-done' : '');
                    const check = document.createElement('input'); check.type = 'checkbox'; check.checked = task.status === 'completed'; check.setAttribute('aria-label', '完成任务：' + task.title);
                    const title = document.createElement('a'); title.href = goalURL(goal,task); title.textContent = task.title;
                    const time = document.createElement('small'); time.textContent = (task.schedules || []).map(slot => slot.time_slot === 'morning' ? '上午' : '下午').join('、');
                    const write = document.createElement('button'); write.type = 'button'; write.className = 'workspace-action'; write.textContent = '写进展'; write.addEventListener('click', () => writeProgress(goal,task));
                    check.addEventListener('change', async () => {
                        if (busy) { check.checked = !check.checked; return; }
                        busy = true; check.disabled = true;
                        try { await setTaskStatus(goal,task.id,check.checked ? 'completed' : 'pending'); feedback.textContent = check.checked ? '任务已完成，可再次勾选撤销。' : '已恢复为待办。'; await load(); }
                        catch(error) { check.checked = !check.checked; feedback.textContent = error.message; }
                        finally { busy = false; check.disabled = false; }
                    });
                    row.append(check,title,time,write); list.append(row);
                });
            } catch(error) {
                if (progress) progress.hidden = true;
                feedback.textContent = '任务加载失败，请重试。';
                const retry = document.createElement('button'); retry.textContent = '重新加载'; retry.className='workspace-action'; retry.onclick=load; list.replaceChildren(retry);
            }
        }
        form.addEventListener('submit', async event => {
            event.preventDefault(); const input = form.querySelector('input'); const title = input.value.trim(); if (!title || busy || !goal) return;
            busy = true; form.querySelector('button').disabled = true;
            try {
                await Workspace.request('/api/goal/task', {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({level:'daily',period:goal.period,task:{title,importance:3,status:'pending'}})});
                input.value = ''; feedback.textContent = '任务已添加。'; await load(); input.focus();
            } catch(error) { feedback.textContent = error.message + '；可进入详细管理调整排期，输入内容已保留。'; }
            finally { busy=false; form.querySelector('button').disabled=false; }
        });
        load();
    });
})();
