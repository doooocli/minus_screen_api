package redis

import (
	"errors"
	"strconv"
	"strings"
)

type ZData struct {
	Score  int64
	Member any
}

func (k *key) ZAdd(data ...*ZData) IntResult {
	args := []any{k.key}
	for _, v := range data {
		args = append(args, v.Score, v.Member)
	}
	return k.cmd("ZADD", args...)
}

func (k *key) ZScore(member any) IntResult {
	return k.cmd("ZSCORE", k.key, member)
}

func (k *key) ZIncrBy(data *ZData) IntResult {
	return k.cmd("ZINCRBY", k.key, data.Score, data.Member)
}

func (k *key) ZCard() IntResult {
	return k.cmd("ZCARD", k.key)
}

func (k *key) ZCount(min, max int64) IntResult {
	return k.cmd("ZCOUNT", k.key, min, max)
}

//

type ZRangeArgs struct {
	Start   any
	Stop    any
	BYSCORE bool
	BYLEX   bool
	REV     bool
	OFFSET  int
	COUNT   int
}

func SetZRange(start, stop any) *ZRangeArgs              { return &ZRangeArgs{Start: start, Stop: stop} }
func (a *ZRangeArgs) ByScore() *ZRangeArgs               { a.BYSCORE = true; return a }
func (a *ZRangeArgs) ByLex() *ZRangeArgs                 { a.BYLEX = true; return a }
func (a *ZRangeArgs) Rev() *ZRangeArgs                   { a.REV = true; return a }
func (a *ZRangeArgs) LimitOffset(offset int) *ZRangeArgs { a.OFFSET = offset; return a }
func (a *ZRangeArgs) LimitCount(count int) *ZRangeArgs   { a.COUNT = count; return a }

func (a *ZRangeArgs) args() ([]any, error) {
	args := []any{a.Start, a.Stop}
	if a.BYSCORE {
		if !checkZScore(a.Start) || !checkZScore(a.Stop) {
			return nil, errors.New("invalid score format")
		}
		args = append(args, "BYSCORE")
	} else if a.BYLEX {
		if !checkZLex(a.Start) || !checkZLex(a.Stop) {
			return nil, errors.New("invalid lex format")
		}
		args = append(args, "BYLEX")
	} else {
		if !checkZRank(a.Start) || !checkZRank(a.Stop) {
			return nil, errors.New("invalid rank format")
		}
	}
	if a.REV {
		args = append(args, "REV")
	}
	if a.COUNT > 0 {
		args = append(args, "LIMIT", a.OFFSET, a.COUNT)
	}
	return args, nil
}

func checkZRank(rank any) bool {
	switch rank.(type) {
	case int, int64:
		return true
	}
	return false
}

func checkZScore(score any) bool {
	switch v := score.(type) {
	case int, int64:
		return true
	case string:
		if v == "+inf" || v == "-inf" {
			return true
		}
		if s, ok := strings.CutPrefix(v, "("); ok {
			if _, err := strconv.ParseInt(s, 10, 64); err == nil {
				return true
			}
		}
	}
	return false
}

func checkZLex(lex any) bool {
	v, ok := lex.(string)
	if !ok {
		return false
	}
	if v == "+" || v == "-" {
		return true
	}
	b := v[0]
	return b == '[' || b == '('
}

func (k *key) ZRange620(a *ZRangeArgs) ListResult {
	args, err := a.args()
	if err != nil {
		return cmdErr(err)
	}
	args = append([]any{k.key}, args...)
	return k.cmd("ZRANGE", args...)
}

func (k *key) ZRange620WithScores(a *ZRangeArgs) ZRangeResult {
	args, err := a.args()
	if err != nil {
		return cmdErr(err)
	}
	args = append([]any{k.key}, args...)
	args = append(args, "WITHSCORES")
	return k.cmd("ZRANGE", args...)
}

//

func (k *key) ZRange(start, stop int) ListResult {
	return k.cmd("ZRANGE", k.key, start, stop)
}

func (k *key) ZRangeWithScores(start, stop int) ZRangeResult {
	return k.cmd("ZRANGE", k.key, start, stop, "WITHSCORES")
}

func (k *key) ZRevRange(start, stop int) ListResult {
	return k.cmd("ZREVRANGE", k.key, start, stop)
}

func (k *key) ZRevRangeWithScores(start, stop int) ZRangeResult {
	return k.cmd("ZREVRANGE", k.key, start, stop, "WITHSCORES")
}

func (k *key) ZRangeByScore(min, max any) ListResult {
	if !checkZScore(min) || !checkZScore(max) {
		return cmdErr(errors.New("invalid score format"))
	}
	return k.cmd("ZRANGEBYSCORE", k.key, min, max)
}

func (k *key) ZRangeByScoreWithScores(min, max any) ZRangeResult {
	if !checkZScore(min) || !checkZScore(max) {
		return cmdErr(errors.New("invalid score format"))
	}
	return k.cmd("ZRANGEBYSCORE", k.key, min, max, "WITHSCORES")
}

func (k *key) ZRangeByScoreWithLimit(min, max any, limitOffset, limitCount int) ListResult {
	if !checkZScore(min) || !checkZScore(max) {
		return cmdErr(errors.New("invalid score format"))
	}
	return k.cmd("ZRANGEBYSCORE", k.key, min, max, "LIMIT", limitOffset, limitCount)
}

func (k *key) ZRangeByScoreWithScoresLimit(min, max any, limitOffset, limitCount int) ZRangeResult {
	if !checkZScore(min) || !checkZScore(max) {
		return cmdErr(errors.New("invalid score format"))
	}
	return k.cmd("ZRANGEBYSCORE", k.key, min, max, "WITHSCORES", "LIMIT", limitOffset, limitCount)
}

func (k *key) ZRevRangeByScore(max, min any) ListResult {
	if !checkZScore(min) || !checkZScore(max) {
		return cmdErr(errors.New("invalid score format"))
	}
	return k.cmd("ZREVRANGEBYSCORE", k.key, max, min)
}

func (k *key) ZRevRangeByScoreWithScores(max, min any) ZRangeResult {
	if !checkZScore(min) || !checkZScore(max) {
		return cmdErr(errors.New("invalid score format"))
	}
	return k.cmd("ZREVRANGEBYSCORE", k.key, max, min, "WITHSCORES")
}

func (k *key) ZRevRangeByScoreWithLimit(max, min any, limitOffset, limitCount int) ListResult {
	if !checkZScore(min) || !checkZScore(max) {
		return cmdErr(errors.New("invalid score format"))
	}
	return k.cmd("ZREVRANGEBYSCORE", k.key, max, min, "LIMIT", limitOffset, limitCount)
}

func (k *key) ZRevRangeByScoreWithScoresLimit(max, min any, limitOffset, limitCount int) ZRangeResult {
	if !checkZScore(min) || !checkZScore(max) {
		return cmdErr(errors.New("invalid score format"))
	}
	return k.cmd("ZREVRANGEBYSCORE", k.key, max, min, "WITHSCORES", "LIMIT", limitOffset, limitCount)
}

func (k *key) ZRank(member any) IntResult {
	return k.cmd("ZRANK", k.key, member)
}

func (k *key) ZRevRank(member any) IntResult {
	return k.cmd("ZREVRANK", k.key, member)
}

func (k *key) ZRem(member ...any) IntResult {
	return k.cmd("ZREM", append([]any{k.key}, member...)...)
}

func (k *key) ZRemRangeByRank(start, stop int) IntResult {
	return k.cmd("ZREMRANGEBYRANK", k.key, start, stop)
}

func (k *key) ZRemRangeByScore(min, max any) IntResult {
	if !checkZScore(min) || !checkZScore(max) {
		return cmdErr(errors.New("invalid score format"))
	}
	return k.cmd("ZREMRANGEBYSCORE", k.key, min, max)
}

func (k *key) ZRangeByLex(min, max string) ListResult {
	if !checkZLex(min) || !checkZLex(max) {
		return cmdErr(errors.New("invalid lex format"))
	}
	return k.cmd("ZRANGEBYLEX", k.key, min, max)
}

func (k *key) ZRangeByLexWithLimit(min, max string, limitOffset, limitCount int) ListResult {
	if !checkZLex(min) || !checkZLex(max) {
		return cmdErr(errors.New("invalid lex format"))
	}
	return k.cmd("ZRANGEBYLEX", k.key, min, max, "LIMIT", limitOffset, limitCount)
}

func (k *key) ZLexCount(min, max string) IntResult {
	if !checkZLex(min) || !checkZLex(max) {
		return cmdErr(errors.New("invalid lex format"))
	}
	return k.cmd("ZLEXCOUNT", k.key, min, max)
}

func (k *key) ZRemRangeByLex(min, max string) IntResult {
	if !checkZLex(min) || !checkZLex(max) {
		return cmdErr(errors.New("invalid lex format"))
	}
	return k.cmd("ZREMRANGEBYLEX", k.key, min, max)
}

type ZAggArgs struct {
	Weights   []int
	Aggregate string // SUM|MIN|MAX
}

func (a *ZAggArgs) args(keys []string) ([]any, error) {
	var args []any
	if a.Weights != nil && len(a.Weights) > 0 {
		if len(a.Weights) != len(keys) {
			return nil, errors.New("ZAggArgs.Weights has different count with keys")
		}
		args = append(args, "WEIGHTS")
		for _, w := range a.Weights {
			args = append(args, w)
		}
	}
	if a.Aggregate != "" {
		if a.Aggregate != "SUM" && a.Aggregate != "MIN" && a.Aggregate != "MAX" {
			return nil, errors.New("ZAggArgs.Aggregate expects SUM|MIN|MAX")
		}
		args = append(args, "AGGREGATE", a.Aggregate)
	}
	return args, nil
}

func (k *key) ZUnionStore(args *ZAggArgs) IntResult {
	if len(k.keys) < 2 {
		return cmdErr(errors.New("must more than 2 keys"))
	}
	keys := k.keys[1:]
	aa := []any{k.key, len(keys)}
	for _, k := range keys {
		aa = append(aa, k)
	}
	if args != nil {
		ab, err := args.args(keys)
		if err != nil {
			return cmdErr(err)
		}
		aa = append(aa, ab...)
	}
	return k.cmd("ZUNIONSTORE", aa...)
}

func (k *key) ZInterStore(args *ZAggArgs) IntResult {
	if len(k.keys) < 2 {
		return cmdErr(errors.New("must more than 2 keys"))
	}
	keys := k.keys[1:]
	aa := []any{k.key, len(keys)}
	for _, k := range keys {
		aa = append(aa, k)
	}
	if args != nil {
		ab, err := args.args(keys)
		if err != nil {
			return cmdErr(err)
		}
		aa = append(aa, ab...)
	}
	return k.cmd("ZINTERSTORE", aa...)
}

func (k *key) ZDiffStore() IntResult {
	if len(k.keys) < 2 {
		return cmdErr(errors.New("must more than 2 keys"))
	}
	keys := k.keys[1:]
	aa := []any{k.key, len(keys)}
	for _, k := range keys {
		aa = append(aa, k)
	}
	return k.cmd("ZDIFFSTORE", aa...)
}

func (k *key) ZScan(args *ScanArgs) error {
	return k.scan("ZSCAN", args)
}

func (k *key) ZPopMin(count int) ZRangeResult {
	if count < 1 {
		count = 1
	}
	return k.cmd("ZPOPMIN", k.key, count)
}

func (k *key) ZPopMax(count int) ZRangeResult {
	if count < 1 {
		count = 1
	}
	return k.cmd("ZPOPMAX", k.key, count)
}

func (k *key) BZPopMin(timeout int) ListResult {
	var args []any
	for _, k := range k.keys {
		args = append(args, k)
	}
	args = append(args, timeout)
	return k.cmd("BZPOPMIN", args...)
}

func (k *key) BZPopMax(timeout int) ListResult {
	var args []any
	for _, k := range k.keys {
		args = append(args, k)
	}
	args = append(args, timeout)
	return k.cmd("BZPOPMAX", args...)
}
