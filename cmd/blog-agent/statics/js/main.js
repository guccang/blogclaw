(function () {
    'use strict';

    var form = document.getElementById('workspaceQueryForm');
    var input = document.getElementById('workspaceQuery');
    var askButton = document.getElementById('askPIButton');
    var hint = document.getElementById('queryHint');
    var quoteText = document.getElementById('dailyQuote');
    var quoteSource = document.getElementById('dailyQuoteSource');

    var quotes = [
        ['把今天能完成的一件小事，做到确实完成。', '给正在行动的自己'],
        ['生活不是等待风暴过去，而是学会在雨中跳舞。', '维维安·格林'],
        ['慢一点没关系，方向对了就仍在抵达。', '给长期主义者'],
        ['你不必很厉害才开始，但要开始才会很厉害。', '给今天的第一步'],
        ['真正重要的事，往往安静地发生在重复里。', '给持续练习的人']
    ];
    var dailyQuote = quotes[(new Date().getDate() - 1) % quotes.length];
    if (quoteText && quoteSource) {
        quoteText.textContent = dailyQuote[0];
        quoteSource.textContent = '— ' + dailyQuote[1];
    }

    document.querySelectorAll('.recent-card-image').forEach(function (image) {
        image.addEventListener('error', function () {
            var card = image.closest('.recent-card');
            image.remove();
            if (card) card.classList.remove('has-media');
        });
    });

    function queryValue() {
        return (input.value || '').trim();
    }

    function openQuery(path, parameter) {
        var query = queryValue();
        if (!query) {
            hint.textContent = '先输入想找的内容或问题。';
            input.focus();
            return;
        }
        window.location.assign(path + '?' + parameter + '=' + encodeURIComponent(query));
    }

    form.addEventListener('submit', function (event) {
        event.preventDefault();
        openQuery('/search', 'match');
    });

    // 聚焦输入框后提示问答快捷键，离开时恢复全局搜索提示。
    const shortcut=form.querySelector('.workbench-shortcut');
    input.addEventListener('focus',()=>{shortcut.textContent='Ctrl / ⌘ Enter 问 AI';});
    input.addEventListener('blur',()=>{shortcut.textContent='Ctrl / ⌘ K';});

    askButton.addEventListener('click', function () {
        Workspace.askAI(queryValue());
    });

    var date = document.getElementById('workbenchDate');
    var today = new Date();
    date.textContent = new Intl.DateTimeFormat('zh-CN', { month: 'long', day: 'numeric', weekday: 'short' }).formatToParts(today)
        .map(function (part) { return part.type === 'weekday' ? ' · ' + part.value : part.value; }).join('');
    date.dateTime = [today.getFullYear(), String(today.getMonth() + 1).padStart(2, '0'), String(today.getDate()).padStart(2, '0')].join('-');

    // 限制单次动效时长，遵从系统减少动态效果的设置。
    var hero = document.querySelector('.workbench-hero');
    var replay = document.getElementById('replayOrbit');
    var motionPreference = window.matchMedia('(prefers-reduced-motion: reduce)');
    function syncMotion() {
        replay.hidden = motionPreference.matches;
        hero.dataset.motion = motionPreference.matches ? 'off' : 'on';
    }
    replay.addEventListener('click', function () {
        if (motionPreference.matches) return;
        hero.dataset.motion = 'off';
        void hero.offsetWidth;
        hero.dataset.motion = 'on';
    });
    if (motionPreference.addEventListener) motionPreference.addEventListener('change', syncMotion);
    syncMotion();
})();
