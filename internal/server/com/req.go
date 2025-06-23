package com

import "net/url"

type ReqArgs map[string]string

func ParsePostForm(kvs url.Values) ReqArgs {
	r := ReqArgs{}
	for k := range kvs {
		r[k] = kvs.Get(k)
	}
	return r
}

func (r ReqArgs) Has(key string) bool {
	_, ok := r[key]
	return ok
}

func (r ReqArgs) Get(key string) string {
	return r[key]
}

func (r ReqArgs) Set(key string, value string) {
	r[key] = value
}

func (r ReqArgs) Del(key string) {
	delete(r, key)
}

func (r ReqArgs) Add(key, value string) {
	r[key] = value
}

func (r ReqArgs) String() string {
	j, _ := JsonEncode(r)
	return j
}

func (r ReqArgs) ToUrlValues() url.Values {
	data := url.Values{}
	for k, v := range r {
		data.Set(k, v)
	}
	return data
}
