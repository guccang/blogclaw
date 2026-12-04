(() => {
    const levels = [{ key:'daily', label:'日目标', icon:'☀️', tone:'#fce8de', accent:'#dc704b' },{ key:'weekly', label:'周目标', icon:'🧭', tone:'#e2f1ee', accent:'#3f9c91' },{ key:'monthly', label:'月目标', icon:'🌙', tone:'#e6edf7', accent:'#325d80' },{ key:'yearly', label:'年目标', icon:'🏔️', tone:'#f4ead9', accent:'#b68c43' }];
    const escapeHTML = (value) => { const span = document.createElement('span'); span.textContent = value || ''; return span.innerHTML; };
    function card(level, goal) {
        const progress = Math.max(0, Math.min(100, Number(goal?.progress || 0)));
        const overview = goal?.overview?.trim();
        const params = new URLSearchParams({ level: level.key });
        if (goal?.period) params.set('period', goal.period);
        const href = `/goal/manage?${params.toString()}`;
        return `<a class="goal-card" href="${href}" style="--tone:${level.tone};--accent:${level.accent}"><div class="goal-icon">${level.icon}</div><p class="goal-level">${level.label}</p><h2 class="${overview ? '' : 'empty'}">${escapeHTML(overview || '还没有设定目标')}</h2><div class="goal-meta"><div class="progress-ring" style="--progress:${progress}%">${progress}%</div><span>${goal ? `${goal.done_tasks || 0}/${goal.total_tasks || 0} 项完成` : '点击开始设定'}</span></div></a>`;
    }
    async function load() { try { const response = await fetch('/api/goals/current'); if (!response.ok) throw new Error('加载失败'); const body = await response.json(); const data = body.data || {}; document.getElementById('goalMap').innerHTML = levels.map((level) => card(level,data[level.key])).join(''); const daily = data.daily; document.getElementById('todayLabel').textContent = daily?.period || new Date().toLocaleDateString('zh-CN',{month:'long',day:'numeric'});  } catch { document.getElementById('goalMap').innerHTML = '<p class="empty-next">目标地图暂时无法加载。</p>'; } }
    load();
})();
