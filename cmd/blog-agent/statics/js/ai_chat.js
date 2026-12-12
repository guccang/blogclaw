// 问答页、搜索结果和阅读助手共用同一套对话操作。上下文按账户和来源隔离。
(() => {
    'use strict';
    // 生成纯文本按钮，避免模型或博客内容被解释为页面代码。
    function button(label, action) {
        const b=document.createElement('button');
        b.type='button';b.textContent=label;b.onclick=action;
        return b;
    }
    // 所有引用使用服务端确定的站内地址，并去除重复项。
    function sources(payload, article) {
        const refs=new Map();
        if (article) refs.set('/get?blogname='+encodeURIComponent(article),article);
        for (const title of payload.sources||[]) refs.set('/get?blogname='+encodeURIComponent(title),title);
        for (const ref of payload.references||[]) {
            const url=Workspace.localURL(ref.url,'');
            if (!url) continue;
            const source=new URL(url,location.origin);
            const kind=source.pathname==='/get'?'博客':source.searchParams.has('task')?'任务':'目标';
            refs.set(url,kind+' · '+ref.title);
        }
        return refs;
    }
    // 把问答和引用送入编辑器。草稿需要用户单独保存。
    function compose(question, answer, refs) {
        const links=[...refs].map(([url,title])=>'- ['+title.replace(/[[\]<>]/g,'')+']('+url+')').join('\n');
        const body=Workspace.draftText(answer)+(links?'\n\n## 参考资料\n\n'+links:'');
        Workspace.compose(question.slice(0,80),body,{returnTo:location.pathname+location.search});
    }
    // 复制失败时选中文字，兼容未开放剪贴板权限的局域网环境。
    async function copy(content,b) {
        try {
            await navigator.clipboard.writeText(content.textContent);
            b.textContent='已复制';
        } catch {
            const range=document.createRange();
            range.selectNodeContents(content);
            const selection=window.getSelection();
            selection.removeAllRanges();selection.addRange(range);
            b.textContent='已选中，请复制';
        }
        setTimeout(()=>b.textContent='复制',2400);
    }
    // 初始化一个局部对话，只有点击快捷动作或提交输入框时才请求 AI。
    function createChat(host, options={}) {
        const {article,search,scope}=options;
        const account=document.documentElement.dataset.viewer;
        const key='blogclaw:dialog:'+JSON.stringify([account,article,search,scope,options.chat]);
        host.classList.add('ai-chat');
        host.innerHTML=`<div class="ai-log" role="log" aria-label="对话记录"></div>
            <form class="ai-input">
                <div class="ai-state" role="status"></div>
                <textarea rows="2" maxlength="1800" aria-label="询问 AI"></textarea>
                <div class="ai-controls">
                    <button type="button" data-reset>新对话</button>
                    <button type="button" data-retry hidden>重试</button>
                    <button type="button" data-stop hidden>停止</button>
                    <button type="submit">发送</button>
                </div>
            </form>`;
        const log=host.querySelector('.ai-log'), form=host.querySelector('form');
        const input=form.querySelector('textarea'), status=form.querySelector('[role=status]');
        const stop=form.querySelector('[data-stop]'), reset=form.querySelector('[data-reset]');
        const submit=form.querySelector('[type=submit]'), retry=form.querySelector('[data-retry]');
        let turns=[], controller, failed;
        // 仅在当前标签页短期保留最近对话。禁用存储不影响对话本身。
        function cache() {
            if (!account) return;
            try {
                if (!turns.length) sessionStorage.removeItem(key);
                else sessionStorage.setItem(key,JSON.stringify({at:Date.now(),turns:turns.slice(-12)}));
            } catch { /* 用户可能禁用浏览器存储。 */ }
        }
        // 渲染一轮问答，来源较多时折叠，模型用量收在详情中。
        function render(turn) {
            const {request,payload}=turn;
            const block=document.createElement('article');
            const question=document.createElement('p');question.className='ai-question';
            question.textContent=request.question;
            if (request.selection) {
                const quote=document.createElement('blockquote');quote.textContent=request.selection;block.append(quote);
            }
            const answer=document.createElement('div');answer.className='ai-response';answer.textContent=payload.text;
            block.append(question,answer);
            const refs=sources(payload,article);
            const draftTitle=article ? article+' · '+request.question : request.question;
            if (refs.size) {
                const group=document.createElement('details');
                group.className='ai-sources';
                const summary=document.createElement('summary');
                summary.textContent='参考资料（'+refs.size+'）';
                group.append(summary);
                group.open=refs.size<=3;
                refs.forEach((title,url)=>{
                    const link=document.createElement('a');
                    link.href=url;link.textContent=title;link.target='_blank';link.rel='noopener';
                    group.append(link);
                });
                block.append(group);
            } else block.append(document.createTextNode(search?'当前筛选下没有匹配的资料。':'未找到相关博客，回答仅供参考。'));
            const actions=document.createElement('div');actions.className='ai-actions';
            const copyButton=button('复制',()=>copy(answer,copyButton));
            const makeTask=button('转为任务',()=>{
                const links=[...refs].map(([url,title])=>title+'\n'+location.origin+url).join('\n');
                const title=payload.text.split(/[\n。！？]/).map(part=>part.replace(/^[\s#*\-•\d.、]+/,'')).find(Boolean);
                Workspace.linkToGoal((title||draftTitle).slice(0,80),'',payload.text+(links?'\n\n'+links:''),false,true);
            });
            actions.append(copyButton,button('保存为博客',()=>compose(draftTitle,payload.text,refs)),makeTask);
            const usage=document.createElement('details');
            const label=document.createElement('summary');label.textContent='用量';
            usage.append(label,document.createTextNode([payload.model,payload.usage?.reported?payload.usage.total_tokens+' Token':'',(payload.duration_ms/1000).toFixed(1)+' 秒'].filter(Boolean).join(' · ')));
            actions.append(usage);block.append(actions);log.append(block);
            return block;
        }
        // 忙碌时阻止重复发送，保留已有回答和用户输入的下一问。
        function busy(value) {
            submit.hidden=value;stop.hidden=!value;
            submit.disabled=value;
            retry.hidden=value || (!failed && !turns.length);
            retry.textContent=failed?'重试':'重新生成';
            reset.disabled=!value && !turns.length && !failed && !input.value;
            input.placeholder=turns.length?'继续追问…':article?'就这篇文章提问…':search?'就这些结果提问…':'想从博客里了解什么？';
            host.setAttribute('aria-busy',String(value));
            options.onBusy?.(value);
        }
        // 取消旧请求后即使网络延迟返回也不能覆盖新对话。
        function cancel() {
            if (!controller) return;
            controller.abort();
        }
        // 历史只包含已完成的轮次，重新生成时保留旧答案直到新回答成功。
        async function ask(request, replace=false) {
            if (controller || !request?.question.trim()) return;
            const job=new AbortController();
            controller=job;
            const history=(replace?turns.slice(0,-1):turns).slice(-4).map(t=>({
                question:t.request.question.slice(0,350),answer:t.payload.text.slice(0,1000)
            }));
            const context=article?{title:article,action:'question'}:search?{search,scope}:{};
            const message=document.createElement('p');
            message.className='ai-question';message.textContent=request.question;
            log.append(message);status.textContent=article?'正在阅读文章…':search?'正在整理搜索结果…':'正在检索博客并生成回答…';
            if (input.value.trim()===request.question) input.value='';
            busy(true);
            message.scrollIntoView({block:'nearest'});
            try {
                const payload=await Workspace.ai(article?'/api/pi/article':'/api/pi/ask',{...context,...request,history},job.signal);
                if (!payload.text) throw new Error('没有收到回答，请重试。');
                if (controller!==job) return;
                message.remove();
                if (replace) {turns.pop();log.lastElementChild?.remove();}
                const turn={request,payload};
                turns.push(turn);failed=null;cache();
                status.textContent='';
                const rendered=render(turn);
                if (rendered.offsetHeight>innerHeight/2) rendered.scrollIntoView({block:'start'});
                else rendered.scrollIntoView({block:'nearest'});
            } catch (error) {
                if (controller!==job) return;
                failed={request,replace};
                if (!input.value) input.value=request.question;
                status.textContent=job.signal.aborted?'已停止，可以修改后再发送。':error.message;
            } finally {
                message.remove();
                if (controller===job) {controller=null;busy(false);}
            }
        }
        // 开始新话题时清空当前来源的上下文，不影响其他文章和搜索。
        function clear() {
            cancel();controller=null;failed=null;turns=[];
            cache();log.replaceChildren();input.value='';status.textContent='';busy(false);input.focus();
        }
        reset.onclick=clear;stop.onclick=cancel;
        retry.onclick=()=>failed?ask(failed.request,failed.replace):ask(turns.at(-1)?.request,true);
        input.oninput=()=>{reset.disabled=false;};
        input.onkeydown=event=>{
            if (!event.isComposing && event.key==='Enter' && !event.shiftKey && !event.altKey && (event.ctrlKey || event.metaKey || !matchMedia('(pointer:coarse)').matches)) {
                event.preventDefault();
                if (!controller) form.requestSubmit();
            }
        };
        form.onsubmit=event=>{
            event.preventDefault();
            const question=input.value.trim();
            if (question) ask({question});
            else input.focus();
        };
        if (account) {
            try {
                const saved=JSON.parse(sessionStorage.getItem(key));
                if (saved && Date.now()-saved.at<1800000 && Array.isArray(saved.turns)) {
                    turns=saved.turns;
                    turns.forEach(render);
                } else sessionStorage.removeItem(key);
            } catch {turns=[];log.replaceChildren();}
        }
        busy(false);
        return {ask,cancel,input,clear};
    }
    window.Workspace.createChat=createChat;
})();
