package obfuscator

import (
	"minus_screen_report/pkg/lib/rand"
	"minus_screen_report/pkg/lib/util"
	"regexp"
	"strings"
)

type Rule struct {
	Percent          int             // 0-100
	ReplaceMap       map[rune][]rune // 替换字符表
	SkipRegex        *regexp.Regexp  // 不替换regex
	AllAsKey         bool            // 将所有替换字符也当作被替换字符
	DistinctRunes    bool            // 替换字符排重
	UseInvisibleRune bool            // 插入不可见字符
	UseInvisibleFunc func(rune) bool // 仅在哪些字符后面插入不可见字符
	RandInvisibleCnt int             // 一次性插入随机个不可见字符
}

var defaultRule = &Rule{Percent: 20}

type Obfuscator struct {
	rule *Rule
}

func New(rule *Rule) *Obfuscator {
	if rule == nil {
		rule = defaultRule
	}
	if rule.AllAsKey {
		for r, rs := range rule.ReplaceMap {
			for i, ri := range rs {
				rule.ReplaceMap[ri] = append(rule.ReplaceMap[ri], r)
				for j, rj := range rs {
					if i != j {
						rule.ReplaceMap[ri] = append(rule.ReplaceMap[ri], rj)
					}
				}
			}
		}
	}
	if rule.DistinctRunes {
		for r, rs := range rule.ReplaceMap {
			rule.ReplaceMap[r] = util.Distinct(rs)
		}
	}
	return &Obfuscator{rule: rule}
}

func (o *Obfuscator) Do(s string) string {
	if o.rule.Percent == 0 {
		return s
	}
	if o.rule.SkipRegex != nil {
		return o.doWithSkip(s)
	}
	return o.do(s)
}

func (o *Obfuscator) do(s string) string {
	runes := []rune(s)
	if rmap := o.rule.ReplaceMap; rmap != nil {
		for i, r := range runes {
			rs, ok := o.rule.ReplaceMap[r]
			if !ok || len(rs) == 0 {
				continue
			}
			if rand.Lt(100) < o.rule.Percent {
				runes[i] = rand.OneOf(rs)
			}
		}
	}
	if !o.rule.UseInvisibleRune {
		return string(runes)
	}
	ret := []rune{}
	for _, r := range runes {
		ret = append(ret, r)
		if f := o.rule.UseInvisibleFunc; f == nil || f(r) {
			if rand.Lt(100) < o.rule.Percent {
				if o.rule.RandInvisibleCnt <= 1 {
					ret = append(ret, rand.OneOf(invisibleRunes))
				} else {
					cnt := rand.In(1, o.rule.RandInvisibleCnt)
					for i := 0; i < cnt; i++ {
						ret = append(ret, rand.OneOf(invisibleRunes))
					}
				}
			}
		}
	}
	return string(ret)
}

func (o *Obfuscator) doWithSkip(s string) string {
	re := o.rule.SkipRegex
	if re == nil {
		return o.do(s)
	}
	matchs := re.FindAllString(s, -1)
	if len(matchs) == 0 {
		return o.do(s)
	}
	unmatchs := re.Split(s, -1)
	ss := []string{}
	for i := range unmatchs {
		ss = append(ss, o.do(unmatchs[i]))
		if i < len(matchs) {
			ss = append(ss, matchs[i])
		}
	}
	return strings.Join(ss, "")
}

func ReplaceMapFromStrings(ss []string) map[rune][]rune {
	m := map[rune][]rune{}
	for _, s := range ss {
		rs := []rune(s)
		if len(rs) < 2 {
			continue
		}
		m[rs[0]] = rs[1:]
	}
	return m
}

var invisibleRunes = initInvisibleRunes()

func initInvisibleRunes() []rune {
	rs := []rune{}
	for i := 0xfe00; i <= 0xfe0f; i++ {
		rs = append(rs, rune(i))
	}
	for i := 0xe0100; i <= 0xe01ef; i++ {
		rs = append(rs, rune(i))
	}
	return rs
}
