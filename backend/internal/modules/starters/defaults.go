package starters

import "github.com/mahtifarahani/hanichi/backend/internal/api"

type seed struct {
	label, emoji, goal string
	category           api.GroupCategory
}

var defaultSeeds = []seed{
	{"React", "⚛️", "https://react.dev/learn", api.GroupCategoryProgramming},
	{"انگلیسی برای مصاحبه", "💼", "می‌خوام برای مصاحبه‌ی کاری انگلیسی صحبت کنم", api.GroupCategoryLanguage},
	{"عادت‌های اتمی", "📚", "می‌خوام کتاب \"عادت‌های اتمی\" رو بخونم و خلاصه‌برداری کنم", api.GroupCategoryPersonalGrowth},
	{"طراحی سیستم", "🏗️", "می‌خوام اصول طراحی سیستم رو یاد بگیرم", api.GroupCategoryProgramming},
	{"TanStack Query", "🔍", "https://tanstack.com/query/latest", api.GroupCategoryProgramming},
}

func defaultStarters() []api.ProjectStarter {
	out := make([]api.ProjectStarter, len(defaultSeeds))
	for i, d := range defaultSeeds {
		category := d.category
		out[i] = api.ProjectStarter{Source: api.ProjectStarterSourceDefault, Label: d.label, Emoji: d.emoji, Goal: d.goal, Category: &category}
	}
	return out
}
