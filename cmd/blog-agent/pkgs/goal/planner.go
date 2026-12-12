// 每日安排按任务的实际排期聚合，原文档位置始终是备注和进展链接的稳定地址。
package goal

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"blog"
	"module"
	"persistence"
)

// TimePlan 用空日期表示待安排。历史任务没有此字段，沿用原来的日历日期。
type TimePlan struct {
	Date  string `json:"date"`
	Start string `json:"start,omitempty"`
	End   string `json:"end,omitempty"`
}

// PlanEntry 保留任务的存储位置，改期不搬移原文档中的信息。
type PlanEntry struct {
	Task
	Level  string `json:"level"`
	Period string `json:"period"`
}

// DayTotals 只统计明确排期的时间，不将估算或半天标签当作实际用时。
type DayTotals struct {
	Total   int `json:"total"`
	Done    int `json:"done"`
	Minutes int `json:"minutes"`
}

// PlanOrigin 保留以前只写概述的目标，按需打开旧记录，不推定日期。
type PlanOrigin struct {
	Level   string `json:"level"`
	Period  string `json:"period"`
	Summary string `json:"summary"`
}

// DayPlanner 一次返回所选日期的清单和对应统计，首页只取清单。
type DayPlanner struct {
	Origins []PlanOrigin         `json:"origins,omitempty"`
	Date    string               `json:"date"`
	Tasks   []PlanEntry          `json:"tasks"`
	Inbox   []PlanEntry          `json:"inbox"`
	Days    map[string]DayTotals `json:"days,omitempty"`
	Focus   *PlanEntry           `json:"focus,omitempty"`
	Source  *Goal                `json:"source,omitempty"`
}

// loadGoalsWithAccount 只读取当前账户的非加密目标，排除同名前缀的普通博客。
func loadGoalsWithAccount(account string) ([]Goal, error) {
	if account == "" {
		return nil, errors.New("请先登录")
	}
	docs, err := persistence.ListBlogsByTitlePrefixWithAccount(account, "目标_")
	if err != nil {
		return nil, err
	}
	goals := make([]Goal, 0, len(docs))
	for _, doc := range docs {
		if doc.Encrypt != 0 || doc.AuthType&(module.EAuthType_encrypt|module.EAuthType_diary) != 0 {
			continue
		}
		var g Goal
		if json.Unmarshal([]byte(doc.Content), &g) != nil || doc.Title != goalTitle(g.Level, g.Period) {
			continue
		}
		switch g.Level {
		case LevelDaily, LevelWeekly, LevelMonthly, LevelYearly:
			goals = append(goals, g)
		}
	}
	return goals, nil
}

// asEntry 只给历史日任务补上原日期，不推断跨周期任务的执行日期。
func asEntry(g *Goal, t Task) PlanEntry {
	if t.Plan == nil {
		t.Plan = &TimePlan{}
		if g.Level == LevelDaily {
			t.Plan.Date = g.Period
		}
	}
	return PlanEntry{Task: t, Level: g.Level, Period: g.Period}
}

// PlanMinutes 校验日期和成对出现的起止时刻，禁止隐式跨天。
func PlanMinutes(p TimePlan) (int, error) {
	if p.Date != "" {
		if _, err := time.Parse(time.DateOnly, p.Date); err != nil {
			return 0, errors.New("请选择有效日期")
		}
	}
	if p.Start == "" && p.End == "" {
		return 0, nil
	}
	if p.Date == "" {
		return 0, errors.New("请先安排日期")
	}
	a, e1 := time.Parse("15:04", p.Start)
	b, e2 := time.Parse("15:04", p.End)
	if e1 != nil || e2 != nil || len(p.Start) != 5 || len(p.End) != 5 || !b.After(a) {
		return 0, errors.New("请填写完整时间，结束时间须晚于开始时间")
	}
	return int(b.Sub(a).Minutes()), nil
}

// plannerView 将旧链接解析为最新安排。统计保留按天的汇总，周一到周日可以跨年。
func plannerView(goals []Goal, date string, full bool, level, period, id string) DayPlanner {
	v := DayPlanner{Date: date, Tasks: []PlanEntry{}, Inbox: []PlanEntry{}, Days: map[string]DayTotals{}}
	for i := range goals {
		g := &goals[i]
		if g.Level != level || g.Period != period {
			continue
		}
		if id == "" {
			v.Source = g
			break
		}
		for _, task := range g.Tasks {
			if task.ID != id {
				continue
			}
			entry := asEntry(g, task)
			v.Focus = &entry
			if entry.Plan.Date != "" {
				v.Date = entry.Plan.Date
			}
			break
		}
		break
	}
	anchor, _ := time.Parse(time.DateOnly, v.Date)
	monday := anchor.AddDate(0, 0, -(int(anchor.Weekday())+6)%7)
	yearPrefix := anchor.Format("2006-")
	weekStart, weekEnd := monday.Format(time.DateOnly), monday.AddDate(0, 0, 6).Format(time.DateOnly)
	for i := range goals {
		g := &goals[i]
		if g.Status == "archived" {
			continue
		}
		if full && g.Level != LevelDaily && strings.TrimSpace(g.Overview) != "" {
			summary := []rune(strings.TrimSpace(g.Overview))
			if len(summary) > 36 {
				summary = append(summary[:36], '…')
			}
			v.Origins = append(v.Origins, PlanOrigin{g.Level, g.Period, string(summary)})
		}
		for _, task := range g.Tasks {
			if task.Status == "cancelled" {
				continue
			}
			e := asEntry(g, task)
			day := e.Plan.Date
			if day == "" {
				if full && task.Status != "completed" {
					v.Inbox = append(v.Inbox, e)
				}
				continue
			}
			if day == v.Date {
				v.Tasks = append(v.Tasks, e)
			}
			if !full || (!strings.HasPrefix(day, yearPrefix) && (day < weekStart || day > weekEnd)) {
				continue
			}
			sum := v.Days[day]
			sum.Total++
			if task.Status == "completed" {
				sum.Done++
			}
			minutes, _ := PlanMinutes(*e.Plan)
			sum.Minutes += minutes
			v.Days[day] = sum
		}
	}
	sort.SliceStable(v.Tasks, func(i, j int) bool {
		a, b := v.Tasks[i].Plan.Start, v.Tasks[j].Plan.Start
		return a != "" && (b == "" || a < b)
	})
	return v
}

// PlannerWithAccount 为日历、首页和 AI 排期提供同一份任务视图。
func PlannerWithAccount(account, date string, full bool, level, period, id string) (DayPlanner, error) {
	goalMutationMu.RLock()
	defer goalMutationMu.RUnlock()
	if date == "" {
		date = time.Now().Format(time.DateOnly)
	}
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return DayPlanner{}, errors.New("日期无效")
	}
	goals, err := loadGoalsWithAccount(account)
	if err != nil {
		return DayPlanner{}, errors.New("无法读取安排")
	}
	return plannerView(goals, date, full, level, period, id), nil
}

// PlanDraft 限定浏览器可以修改的字段，保留已有的备注、关联、进度及其他元数据。
type PlanDraft struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Start       string `json:"start"`
	End         string `json:"end"`
}

// PlanChange 同日新增支持整批确认，修改已有任务使用原来的三段标识。
type PlanChange struct {
	Action       string      `json:"action"`
	Date         string      `json:"date"`
	Level        string      `json:"level"`
	Period       string      `json:"period"`
	ID           string      `json:"id"`
	Status       string      `json:"status"`
	Drafts       []PlanDraft `json:"drafts"`
	AllowOverlap bool        `json:"allow_overlap"`
	Subtasks     *[]Subtask  `json:"subtasks"`
}

var errOverlap = errors.New("时间重叠")

// applyDraft 检查当天所有来源的安排及同批草稿，允许用户明确选择保留重叠。
func applyDraft(task *Task, d PlanDraft, c PlanChange, occupied []PlanEntry) error {
	d.Title = strings.TrimSpace(d.Title)
	if d.Title == "" || len([]rune(d.Title)) > 160 {
		return errors.New("请填写 1 到 160 字的任务名称")
	}
	p := TimePlan{Date: c.Date, Start: d.Start, End: d.End}
	if _, err := PlanMinutes(p); err != nil {
		return err
	}
	if !c.AllowOverlap && p.Start != "" {
		for _, other := range occupied {
			if c.Action == "edit" && other.Level == c.Level && other.Period == c.Period && other.ID == c.ID {
				continue
			}
			if other.Plan.Start != "" && p.Start < other.Plan.End && other.Plan.Start < p.End {
				return fmt.Errorf("%w，%s–%s 已安排「%s」", errOverlap, other.Plan.Start, other.Plan.End, other.Title)
			}
		}
	}
	task.Title, task.Description = d.Title, d.Description
	// 只改备注或名称时原样保留旧时段。用户明确改期后才改用新时间。
	if c.Action == "edit" && task.Plan == nil && p.Start == "" && ((c.Level == LevelDaily && p.Date == c.Period) || (c.Level != LevelDaily && p.Date == "")) {
		return nil
	}
	if p.Date == "" && task.Status == "completed" {
		return errors.New("请先取消完成状态，再移到待安排")
	}
	task.Plan = &p
	task.Schedules, task.ScheduledWeekday, task.TimeSlot = nil, 0, ""
	return nil
}

// changePlanWithAccount 在同一把写锁内校验和保存，避免部分添加或覆盖同时写入的进展。
func changePlanWithAccount(account string, c PlanChange) ([]PlanEntry, error) {
	goalMutationMu.Lock()
	defer goalMutationMu.Unlock()
	if _, err := PlanMinutes(TimePlan{Date: c.Date}); err != nil {
		return nil, err
	}
	goals, err := loadGoalsWithAccount(account)
	if err != nil {
		return nil, errors.New("无法读取安排")
	}
	now := time.Now()
	stamp := now.Format(time.DateTime)
	var occupied []PlanEntry
	if c.Date != "" {
		occupied = plannerView(goals, c.Date, false, "", "", "").Tasks
	}
	if c.Action == "add" {
		if len(c.Drafts) < 1 || len(c.Drafts) > 32 {
			return nil, errors.New("请选择 1 至 32 项任务")
		}
		storage := c.Date
		if storage == "" {
			storage = now.Format(time.DateOnly)
		}
		g := newGoal(LevelDaily, storage)
		found := false
		for i := range goals {
			if goals[i].Level == LevelDaily && goals[i].Period == storage {
				g = &goals[i]
				found = true
				break
			}
		}
		// 有同名加密或无效文档时，不得覆盖它。
		if g.Status == "archived" || (!found && blog.GetBlogWithAccount(account, goalTitle(LevelDaily, storage)) != nil) {
			return nil, errors.New("该日期无法添加任务")
		}
		added := make([]PlanEntry, 0, len(c.Drafts))
		for i, d := range c.Drafts {
			t := Task{ID: fmt.Sprintf("p%d-%d", now.UnixNano(), i), Status: "pending", CreatedAt: stamp, UpdatedAt: stamp}
			if err := applyDraft(&t, d, c, occupied); err != nil {
				return nil, err
			}
			normalizeTaskPlanning(&t)
			g.Tasks = append(g.Tasks, t)
			e := asEntry(g, t)
			added = append(added, e)
			occupied = append(occupied, e)
		}
		if err := SaveGoal(account, g); err != nil {
			return nil, err
		}
		return added, nil
	}
	for i := range goals {
		g := &goals[i]
		if g.Level != c.Level || g.Period != c.Period || g.Status == "archived" {
			continue
		}
		for j := range g.Tasks {
			t := &g.Tasks[j]
			if t.ID != c.ID || c.ID == "" {
				continue
			}
			switch c.Action {
			case "edit":
				if len(c.Drafts) != 1 {
					return nil, errors.New("请提交一项修改")
				}
				if err := applyDraft(t, c.Drafts[0], c, occupied); err != nil {
					return nil, err
				}
				if c.Subtasks != nil {
					t.Subtasks = *c.Subtasks
				}
			case "status":
				switch c.Status {
				case "pending", "completed", "in_progress", "cancelled":
					t.Status = c.Status
				default:
					return nil, errors.New("无效的任务状态")
				}
			default:
				return nil, errors.New("未知的操作")
			}
			t.UpdatedAt = stamp
			if err := SaveGoal(account, g); err != nil {
				return nil, err
			}
			return []PlanEntry{asEntry(g, *t)}, nil
		}
	}
	return nil, errors.New("未找到可编辑的任务")
}
