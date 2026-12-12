// 每日安排与统计共用一个日期。页面只保存当前视图，数据以服务端为准。
(() => {
    'use strict';
    const {localDay, timeLabel, change, setTaskStatus, writeProgress, goalURL} = WorkspaceTasks;
    const params = new URLSearchParams(location.search);
    let date = params.get('date') || (params.get('level') === 'daily' && params.get('period')) || localDay();
    let range = ['day','week','month','year'].includes(params.get('range')) ? params.get('range') : 'day';
    if (params.get('view') === 'review') range='week';
    let stats = params.get('view') === 'review' || params.get('view') === 'stats';
    let data, generation = 0, loading = false;
    // 按 ID 读取本页控件。
    function el(id) { return document.getElementById(id); }
    // 只将任务和模型提供的文本放进文本节点。
    function text(tag, value, className = '') {
        const n = document.createElement(tag);
        n.textContent = value;
        n.className = className;
        return n;
    }
    // 列表操作均为原生按钮，支持触屏和键盘。
    function button(label, action, className) {
        const b = text('button', label, className);
        b.type = 'button';
        b.onclick = action;
        return b;
    }
    // 以本地中午为锚点计算相邻日，避免夏令时改变日期。
    function shift(day, n) {
        const d = new Date(day+'T12:00:00');
        d.setDate(d.getDate()+n);
        return localDay(d);
    }
    // 一周从周一开始。
    function weekStart(day) {
        return shift(day, -((new Date(day+'T12:00:00').getDay()+6)%7));
    }
    // 将计划分钟换算成人们安排时间时使用的单位。
    function duration(minutes) {
        return (minutes>=60 ? Math.floor(minutes/60)+' 小时 ' : '') + (minutes%60 || !minutes ? minutes%60+' 分钟' : '');
    }
    // 用自然日历区间统计，跨月、跨年周也只计入各自的七天。
    function rangeOf(day, unit) {
        if (unit==='week') return [weekStart(day),shift(weekStart(day),6)];
        if (unit==='month') {
            const end = new Date(day+'T12:00:00');
            end.setMonth(end.getMonth()+1,0);
            return [day.slice(0,7)+'-01',localDay(end)];
        }
        if (unit==='year') return [day.slice(0,4)+'-01-01',day.slice(0,4)+'-12-31'];
        return [day,day];
    }
    // 在相邻统计区间之间跳转，避免月末跳过短月。
    function step(n) {
        const [from,to] = rangeOf(date,stats?range:'day');
        load(shift(n>0?to:from,n));
    }
    // 把本周的完成情况标在日期下方，直接点选一天即可打开。
    function renderWeek() {
        const week = el('planWeek');
        week.replaceChildren();
        const start = weekStart(date);
        for (let i=0; i<7; i++) {
            const day = shift(start,i), counts = data.days?.[day];
            const b = button('',()=>load(day));
            b.setAttribute('aria-label',day+(counts?'，已完成 '+counts.done+'/'+counts.total:''));
            b.setAttribute('aria-pressed',String(day===date));
            if (day===localDay()) b.setAttribute('aria-current','date');
            b.append(text('small',day===localDay()?'今天':'周'+'一二三四五六日'[i]),text('strong',Number(day.slice(-2))));
            if (counts) b.append(text('span',counts.done+'/'+counts.total));
            week.append(b);
        }
    }
    // 展开统计明细时，使用同一份按天汇总的数据，不再请求四类目标。
    function renderStats() {
        const [from,to] = rangeOf(date,range);
        el('rangeTitle').textContent = from===to ? from : from+' 至 '+to;
        const totals = el('statTotals'), days = el('statDays');
        days.replaceChildren();
        totals.replaceChildren();
        let total=0, done=0, minutes=0;
        const rows = Object.entries(data.days || {}).filter(([day])=>day>=from && day<=to).sort(([a],[b])=>b.localeCompare(a));
        for (const [day,v] of rows) {
            total+=v.total; done+=v.done; minutes+=v.minutes;
            const b = button('',()=>{stats=false;load(day);},'stat-row');
            const bar = document.createElement('progress');
            bar.max=v.total; bar.value=v.done; bar.setAttribute('aria-label','完成进度');
            b.append(text('time',day),bar,text('span',v.done+' / '+v.total),text('span',duration(v.minutes)));
            days.append(b);
        }
        for (const [name,value] of [['已完成',done+' / '+total],['完成率',total?Math.round(done/total*100)+'%':'—'],['计划时长',duration(minutes)]]) {
            const item = document.createElement('div');
            item.append(text('dt',name),text('dd',value));
            totals.append(item);
        }
        if (!rows.length) days.append(text('p','这段时间没有安排。'));
        document.querySelectorAll('[data-range]').forEach(b=>b.setAttribute('aria-pressed',String(b.dataset.range===range)));
    }
    // 复选框只提交任务状态，失败时还原勾选。
    async function toggle(entry, check) {
        check.disabled = true;
        try {
            await setTaskStatus(entry,entry.id,check.checked?'completed':'pending');
            await load(date);
        } catch (error) {
            check.checked = !check.checked;
            el('planFeedback').textContent = error.message;
        } finally { check.disabled = false; }
    }
    // 显示历史来源时不把当前任务重复记入原来的日期。
    function origin(entry) {
        return entry.level==='daily' ? '' : '来自 '+entry.period;
    }
    // 时间和标题都能直接打开编辑器，写进展沿用博客的关联与重试逻辑。
    function renderItem(entry,inbox) {
        const done = entry.status==='completed';
        const row = text('div','','plan-item'+(done?' is-done':''));
        const title = button(entry.title,()=>edit(entry),'plan-title');
        if (inbox) {
            if (origin(entry)) title.append(text('small',origin(entry)));
            row.append(title,button('安排',()=>edit(entry,date),'plan-schedule'));
        } else {
            const check = document.createElement('input');
            check.type='checkbox'; check.checked=done;
            check.setAttribute('aria-label','完成任务 '+entry.title);
            check.onchange=()=>toggle(entry,check);
            const time = button(timeLabel(entry)||'设时间',()=>edit(entry,undefined,true),'plan-hour');
            time.setAttribute('aria-label','调整时间 '+entry.title);
            const notes = [origin(entry),entry.status==='in_progress'?'进行中':'',entry.notes?.length?entry.notes.length+' 条进展':''].filter(Boolean);
            if (notes.length) title.append(text('small',notes.join(' · ')));
            row.append(time,check,title,button('写进展',()=>writeProgress(entry,entry),'plan-write'));
        }
        return row;
    }
    // 历史概述仅在通过搜索或旧目标链接打开时显示。
    function renderSource() {
        const area=el('planSource'),g=data.source;
        area.hidden=!g || stats;
        area.replaceChildren();
        if (!g) return;
        area.append(text('strong',g.period+' · 原目标'),text('p',g.overview||''));
        if (g.overview) area.append(button('用这段内容排期',()=>{
            document.dispatchEvent(new CustomEvent('planner:prefill',{detail:{text:g.overview}}));
        }));
        for (const task of g.tasks || []) {
            const link=text('a',task.title);
            link.href=goalURL(g,task);
            area.append(link);
        }
    }
    // 记住当前视图和统计范围，刷新时仍留在用户查看的位置。
    function syncLocation() {
        const q=new URLSearchParams({date});
        if (data.source) {q.set('level',data.source.level);q.set('period',data.source.period);}
        if (stats) {q.set('view','stats');q.set('range',range);}
        history.replaceState({},'',location.pathname+'?'+q);
    }
    // 切换每日安排和统计，保持焦点日期不变。
    function render() {
        el('showDay').setAttribute('aria-pressed',String(!stats));
        el('showStats').setAttribute('aria-pressed',String(stats));
        el('planStats').hidden=!stats;
        el('planDay').hidden=stats;
        el('planWeek').hidden=stats;
        el('daySummary').hidden=stats;
        el('jumpInbox').hidden=stats;
        el('planAI').hidden=stats;
        const unit=stats ? {day:'天',week:'周',month:'月',year:'年'}[range] : '天';
        el('previousDay').setAttribute('aria-label','前一'+unit);
        el('nextDay').setAttribute('aria-label','后一'+unit);
        renderSource();
        if (stats) {renderStats();return;}
        renderWeek();
        const v=data.days?.[date] || {total:0,done:0,minutes:0};
        el('daySummary').textContent='已完成 '+v.done+' / '+v.total;
        el('dayLabel').textContent=date===localDay()?'今日时间表':'时间表';
        el('timeSummary').textContent='计划 '+duration(v.minutes);
        el('inboxCount').textContent=data.inbox.length+' 项';
        const previous=el('originHistory');
        previous.hidden=!data.origins?.length;
        const links=previous.querySelector('div');
        links.replaceChildren();
        for (const item of data.origins||[]) {
            const link=text('a',item.period+' · '+item.summary);
            link.href=goalURL(item)+'&date='+date;
            links.append(link);
        }
        const list=el('dayList'),inbox=el('inboxList');
        list.replaceChildren(...data.tasks.map(t=>renderItem(t,false)));
        inbox.replaceChildren(...data.inbox.map(t=>renderItem(t,true)));
        if (!data.tasks.length) list.append(text('p','还没有安排。直接添加任务，或让 AI 帮你排时间。','plan-empty'));
        if (!data.inbox.length) inbox.append(text('p','暂时没有待安排的事。','plan-empty'));
    }
    // 禁止旧请求覆盖新日期，加载失败时绝不把新任务写入上一次的日期。
    async function load(day, deep=false) {
        if (!/^\d{4}-\d\d-\d\d$/.test(day)) day=localDay();
        const current=++generation;
        loading=true;
        el('planAI').disabled=true;
        el('planFeedback').textContent='';
        el('planReload').hidden=true;
        el('planDate').value=day;
        const q=new URLSearchParams({date:day,full:'1'});
        if (deep) for (const k of ['level','period','task']) if (params.has(k)) q.set(k,params.get(k));
        try {
            const result=await Workspace.request('/api/planner?'+q);
            if (current!==generation) return;
            data=result.data;
            date=data.date;
            el('planDate').value=date;
            el('planAI').disabled=false;
            render();
            syncLocation();
            if (deep && data.focus) edit(data.focus);
            else if (deep && params.has('task')) el('planFeedback').textContent='原任务已不存在。';
        } catch (error) {
            if (current!==generation) return;
            el('planFeedback').textContent='无法加载安排，请重试。';
            el('planReload').hidden=false;
            el('planDate').value=date;
            el('planReload').onclick=()=>load(day,deep);
        } finally { if (current===generation) loading=false; }
    }
    // 有明确日期时保留在当天，暂时没有日期的想法只进入待安排。
    async function quick(event) {
        event.preventDefault();
        const form=event.currentTarget, fields=form.elements, submit=event.submitter || form.querySelector('[type=submit]');
        const title=fields.title.value.trim();
        if (!title) {el('planFeedback').textContent='请输入任务名称。';fields.title.focus();return;}
        if (loading || submit.disabled) return;
        const inbox=form===el('inboxAdd');
        const draft={title,start:fields.start?.value,end:fields.end?.value};
        submit.disabled=true;
        try {
            await change({action:'add',date:inbox?'':date,drafts:[draft]});
            form.reset();
            if (!inbox) setQuickTime(false);
            await load(date);
            fields.title.focus();
        } catch (error) {el('planFeedback').textContent=error.message;}
        finally {submit.disabled=false;}
    }
    // 收起时间选择时清除隐藏字段，避免带入下一项任务。
    function setQuickTime(open) {
        el('quickTimes').hidden=!open;
        el('setTime').setAttribute('aria-expanded',String(open));
        el('setTime').textContent=open?'不设时间':'设时间';
        for (const field of el('quickTimes').querySelectorAll('input')) {
            field.required=open;
            if (!open) field.value='';
        }
        if (open) el('quickAdd').elements.start.focus();
    }

    const modal=el('taskDialog'), form=el('taskForm'), fields=form.elements;
    let active, saving=false;
    // 只将站内博客地址变成链接，其他备注按普通文本展示。
    function linkedNote(content) {
        const p=text('p','');
        for (const part of content.split(/(https?:\/\/[^\s]+|\/get\?blogname=[^\s]+)/g)) {
            const url=Workspace.localURL(part,'');
            if (/^\/get\?blogname=/.test(url) && /^(https?:|\/get)/.test(part)) {
                const link=text('a',new URL(url,location.origin).searchParams.get('blogname')||'查看博客');
                link.href=url;
                p.append(link);
            } else p.append(part);
        }
        return p;
    }
    // 子任务随主任务统一提交，已有标识保持不变。
    function subtask(item={}) {
        const row=text('div','','plan-subtask');
        row.dataset.id=item.id || Workspace.token();
        const check=document.createElement('input'), title=document.createElement('input');
        check.type='checkbox';check.checked=item.status==='completed';check.setAttribute('aria-label','子任务完成');
        title.value=item.title||'';title.placeholder='子任务名称';title.setAttribute('aria-label','子任务名称');
        row.append(check,title,button('移除',()=>row.remove()));
        el('subtaskList').append(row);
        if (!item.id) title.focus();
    }
    // 打开详情时保留原日期、说明、备注和半天标签；用户点「安排」时预填所选日。
    function edit(entry, target=entry.plan.date, timeOnly=false) {
        active=entry;
        form.reset();
        fields.title.value=entry.title;
        fields.date.value=target;
        fields.start.value=entry.plan.start||'';
        fields.end.value=entry.plan.end||'';
        fields.description.value=entry.description||'';
        el('taskDialogTitle').textContent='任务详情';
        el('unsetDate').hidden=entry.status==='completed';
        el('taskOrigin').textContent=[origin(entry),entry.status==='cancelled'?'已取消':'',!entry.plan.start?timeLabel(entry):''].filter(Boolean).join(' · ');
        el('taskLinks').replaceChildren();
        // 说明中的来源单独展示为链接，不重复整段说明。
        for (const link of linkedNote(entry.description||'').querySelectorAll('a')) el('taskLinks').append(link);
        el('taskExtra').hidden=false;
        el('taskExtra').open=false;
        el('taskExtra').querySelector('summary').textContent='子任务、备注与关联博客'+(entry.notes?.length?'（'+entry.notes.length+' 条记录）':'');
        el('taskNotes').replaceChildren(...(entry.notes||[]).map(n=>linkedNote(n.content)));
        el('subtaskList').replaceChildren();
        (entry.subtasks||[]).forEach(subtask);
        el('copyTask').hidden=false;
        el('cancelTask').hidden=false;
        el('cancelTask').textContent=entry.status==='cancelled'?'恢复任务':'取消任务';
        form.querySelector('[role=status]').textContent='';
        modal.showModal();
        (timeOnly?fields.start:fields.title).focus();
    }
    // 复制到次日只复用内容和时间，任务完成状态与原进展互不影响。
    el('copyTask').onclick=()=>{
        fields.date.value=shift(fields.date.value||date,1);
        active=null;
        el('unsetDate').hidden=false;
        fields.note.value='';
        el('taskDialogTitle').textContent='再安排一次';
        el('taskOrigin').textContent='将新建独立任务，原安排不变。';
        el('taskExtra').hidden=el('copyTask').hidden=el('cancelTask').hidden=true;
        fields.date.focus();
    };
    el('addSubtask').onclick=()=>subtask();
    el('unsetDate').onclick=()=>{fields.date.value=fields.start.value=fields.end.value='';};
    el('cancelTask').onclick=async()=>{
        if (!active || saving) return;
        const restore=active.status==='cancelled';
        if (!restore && !confirm('取消「'+active.title+'」？任务将从时间表和统计中移除。')) return;
        saving=true;
        try {
            await setTaskStatus(active,active.id,restore?'pending':'cancelled');
            modal.close(); await load(date);
        } catch (error) {form.querySelector('[role=status]').textContent=error.message;}
        finally {saving=false;}
    };
    // 保存后定位到目标日期，备注失败时保留原输入并允许单独重试。
    form.onsubmit=async event=>{
        event.preventDefault();
        if (saving) return;
        const status=form.querySelector('[role=status]');
        const draft={title:fields.title.value.trim(),description:fields.description.value,start:fields.start.value,end:fields.end.value};
        const target=fields.date.value;
        const payload={action:active?'edit':'add',date:target,drafts:[draft]};
        if (active) {
            const {level,period,id}=active;
            const subtasks=[...el('subtaskList').children].map(row=>({id:row.dataset.id,title:row.children[1].value.trim(),status:row.children[0].checked?'completed':'pending'})).filter(t=>t.title);
            Object.assign(payload,{level,period,id,subtasks});
        }
        const note=fields.note.value.trim();
        saving=true;
        status.textContent='正在保存…';
        try {
            const [saved]=await change(payload);
            if (note) {
                try {
                    await Workspace.request('/api/goal/task/note',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({level:saved.level,period:saved.period,task_id:saved.id,content:note})});
                } catch {
                    status.textContent='任务已保存，备注未保存，请重试。';
                    await load(target||date);
                    return;
                }
            }
            modal.close(); await load(target||date);
        } catch (error) {status.textContent=error.message;}
        finally {saving=false;}
    };
    modal.oncancel=event=>{if(saving)event.preventDefault();};
    modal.querySelector('[data-close]').onclick=()=>{if (!saving) modal.close();};
    el('setTime').onclick=()=>setQuickTime(el('quickTimes').hidden);
    el('quickAdd').onsubmit=el('inboxAdd').onsubmit=quick;
    el('previousDay').onclick=()=>step(-1);
    el('nextDay').onclick=()=>step(1);
    el('jumpInbox').onclick=()=>{el('inboxAdd').elements.title.focus();document.querySelector('.plan-inbox').scrollIntoView({block:'start'});};
    el('goToday').onclick=()=>load(localDay());
    el('planDate').onchange=event=>{if(event.target.value)load(event.target.value);};
    el('showDay').onclick=()=>{stats=false;load(date);};
    el('showStats').onclick=()=>{stats=true;load(date);};
    document.querySelectorAll('[data-range]').forEach(b=>b.onclick=()=>{range=b.dataset.range;render();syncLocation();});
    document.addEventListener('planner:saved',event=>load(event.detail.date));
    load(date,true);
})();
