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
    // 使用浏览器本地日历日期，避免跨时区时 UTC 日期提前或滞后一天。
    function localDay(d = new Date()) {
        return [String(d.getFullYear()).padStart(4,'0'), String(d.getMonth()+1).padStart(2,'0'), String(d.getDate()).padStart(2,'0')].join('-');
    }
    // 只有用户明确选择保留重叠时，才重复提交整批安排。
    async function change(payload) {
        const response = await fetch('/api/planner', {method:'POST', credentials:'same-origin', headers:{'Content-Type':'application/json'}, body:JSON.stringify(payload)});
        if (response.status === 401 || response.redirected) throw new Error('登录已过期，请重新登录');
        const result = await response.json();
        if (response.status === 409 && !payload.allow_overlap && confirm(result.message + '。仍要保留重叠的安排吗？')) {
            return change({...payload, allow_overlap:true});
        }
        if (!response.ok || !result.success) throw new Error(result.message || '保存失败，请重试');
        return result.data;
    }
    // 勾选时只改状态，避免把旧的排期、说明和进展覆盖回去。
    function setTaskStatus(goal, taskID, status) {
        return change({action:'status',level:goal.level,period:goal.period,id:taskID,status});
    }
    // 旧任务原有的半天标签只在原日期展示。
    function timeLabel(task) {
        if (task.plan?.start) return task.plan.start+'–'+task.plan.end;
        if (task.level!=='daily' || !task.plan?.date) return '';
        return (task.schedules || (task.time_slot ? [task] : [])).map(slot => slot.time_slot==='morning'?'上午':'下午').join('、');
    }
    // 把进展写成博客，保存后再将博客地址加入任务记录。
    function writeProgress(goal, task) {
        Workspace.compose(task.title + ' · 进展 ' + new Date().toLocaleString('sv-SE'), '\n\n[关联目标](' + goalURL(goal,task) + ')', { level:goal.level, period:goal.period, task:task.id, returnTo:goalURL(goal,task) });
    }
    window.WorkspaceTasks = { goalURL, setTaskStatus, writeProgress, localDay, change, timeLabel };
    panels.forEach(panel => {
        const home = document.documentElement.dataset.page === 'main';
        panel.classList.add('workspace-task-panel');
        panel.innerHTML = `<div class="workspace-task-heading"><h2>${home ? '今日任务' : '今日目标'}</h2><a href="/goal">${home ? '管理目标' : '详细管理'}</a></div>${home ? '<div class="workbench-progress" hidden><span class="workbench-meter" aria-hidden="true"><i></i></span><span aria-live="polite"></span></div>' : ''}<div class="workspace-task-list"></div><form class="workspace-task-add"><input aria-label="添加今日任务" maxlength="160" required placeholder="今天要完成什么？"><button type="submit">添加任务</button></form><p class="workspace-feedback" role="status"></p>`;
        const list = panel.querySelector('.workspace-task-list');
        const progress = panel.querySelector('.workbench-progress');
        const form = panel.querySelector('form');
        const feedback = panel.querySelector('[role=status]');
        let goal, busy = false;
        // 从当前账户读取今天的任务；加载失败提供就地重试。
        async function load() {
            try {
                const body = await Workspace.request('/api/planner?date='+localDay()); goal = body.data;
                list.replaceChildren();
                const tasks = goal.tasks;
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
                    const title = document.createElement('a'); title.href = goalURL(task,task); title.textContent = task.title;
                    const time = document.createElement('small'); time.textContent = timeLabel(task);
                    const write = document.createElement('button'); write.type = 'button'; write.className = 'workspace-action'; write.textContent = '写进展'; write.addEventListener('click', () => writeProgress(task,task));
                    check.addEventListener('change', async () => {
                        if (busy) { check.checked = !check.checked; return; }
                        busy = true; check.disabled = true;
                        try { await setTaskStatus(task,task.id,check.checked ? 'completed' : 'pending'); feedback.textContent = check.checked ? '任务已完成，可再次勾选撤销。' : '已恢复为待办。'; await load(); }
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
                await change({action:'add',date:localDay(),drafts:[{title}]});
                input.value = ''; feedback.textContent = '任务已添加。'; await load(); input.focus();
            } catch(error) { feedback.textContent = error.message + '，输入内容已保留。'; }
            finally { busy=false; form.querySelector('button').disabled=false; }
        });
        load();
    });
})();
