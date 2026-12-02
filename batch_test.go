package tgbotapi

import "testing"

func TestInlineConfigDisableCache(t *testing.T) {
	cases := []struct {
		name   string
		config InlineConfig
		want   string
		set    bool
	}{
		{"unset", InlineConfig{InlineQueryID: "1"}, "", false},
		{"cache time", InlineConfig{InlineQueryID: "1", CacheTime: 30}, "30", true},
		{"disable cache", InlineConfig{InlineQueryID: "1", DisableCache: true}, "0", true},
	}
	for _, c := range cases {
		params, err := c.config.params()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		got, ok := params["cache_time"]
		if ok != c.set || got != c.want {
			t.Errorf("%s: cache_time = %q (present %v), want %q (present %v)", c.name, got, ok, c.want, c.set)
		}
	}
}

func TestBatchMessageConfigs(t *testing.T) {
	forward := ForwardMessagesConfig{BaseChat: BaseChat{ChatID: 1}, FromChatID: 2, MessageIDs: []int{3, 4}}
	copyCfg := CopyMessagesConfig{BaseChat: BaseChat{ChatID: 1}, FromChannelUsername: "@src", MessageIDs: []int{3, 4}, RemoveCaption: true}
	del := DeleteMessagesConfig{ChatID: 1, MessageIDs: []int{3, 4}}

	checks := []struct {
		name   string
		c      Chattable
		method string
		want   Params
	}{
		{"forward", forward, "forwardMessages", Params{"chat_id": "1", "from_chat_id": "2", "message_ids": "[3,4]"}},
		{"copy", copyCfg, "copyMessages", Params{"chat_id": "1", "from_chat_id": "@src", "message_ids": "[3,4]", "remove_caption": "true"}},
		{"delete", del, "deleteMessages", Params{"chat_id": "1", "message_ids": "[3,4]"}},
	}
	for _, c := range checks {
		if c.c.method() != c.method {
			t.Errorf("%s: method %q, want %q", c.name, c.c.method(), c.method)
		}
		params, err := c.c.params()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(params) != len(c.want) {
			t.Errorf("%s: params %v, want %v", c.name, params, c.want)
		}
		for k, v := range c.want {
			if params[k] != v {
				t.Errorf("%s: %s = %q, want %q", c.name, k, params[k], v)
			}
		}
	}
}
