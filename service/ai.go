package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

//ai chat

// 预设答案结构：将每个预设答案绑定一组关键词
var presetKeywords = []struct {
	keywords []string // 触发关键词列表
	answer   string   // 对应的答案（柔和真诚版）
}{
	{
		keywords: []string{"发布", "上架", "挂闲置"},
		answer:   "想发布闲置的话，点击首页的「发布闲置」按钮，上传图片、填好信息就能发布啦！期待您的宝贝被更多人看到～",
	},
	{
		keywords: []string{"联系", "沟通", "私信", "聊天"},
		answer:   "您可以在商品详情页点击「联系卖家」，直接给卖家发私信哦。如果卖家设置了联系方式，也会展示给您～",
	},
	{
		keywords: []string{"规则", "规定", "须知", "协议"},
		answer:   "平台主要为大家提供信息展示和支付保障，交易细节需要您和卖家友好商量。建议当面交易或使用担保支付，更安心～",
	},
	{
		keywords: []string{"支付", "付款", "付钱"},
		answer:   "目前我们支持支付宝支付，您在下单时选择支付宝，扫码或登录即可完成付款，非常方便～",
	},
	{
		keywords: []string{"退货", "退款", "售后", "退换"},
		answer:   "亲，如果需要退货/退款，建议您先和卖家友好沟通哦。双方协商一致后，在订单页面发起售后申请，我们会尽快帮您处理～",
	},
	// 可根据需要继续添加
}

// 精确匹配的预设（用于前端按钮发送的完全一致问题）
var exactPreset = map[string]string{
	"怎么发布商品？":   "点击首页「发布闲置」，上传图片、填好信息，一键发布！",
	"怎么联系卖家？":   "在商品详情页点击「联系卖家」按钮，就可以和卖家私信沟通啦，祝您交流愉快！",
	"交易规则是什么？":  "平台主要为提供物品信息和资金保障，交易细节建议您和卖家友好商量，当面交易或使用担保支付更放心哦！",
	"支持哪些支付方式？": "目前我们仅支持支付宝支付，您在下单时选择支付宝就能轻松付款啦！",
	"退货流程怎么走？":  "如果需要退货，先和卖家友好协商，双方同意后在订单页面申请售后，我们会协助您处理！",
}

// DeepSeek API Key（临时硬编码，后续务必改为环境变量）
const deepseekAPIKey = "sk-Key"

type deepseekRequest struct {
	Model    string        `json:"model"`
	Messages []deepseekMsg `json:"messages"`
}

type deepseekMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type deepseekResponse struct {
	Choices []struct {
		Message deepseekMsg `json:"message"`
	} `json:"choices"`
}

// callDeepSeek 调用大模型 API
func callDeepSeek(question string) (string, error) {
	url := "https://api.deepseek.com/v1/chat/completions"

	messages := []deepseekMsg{
		{
			Role:    "system",
			Content: "你是校园二手交易平台的智能客服。请用温暖、真诚的语气回答用户问题。用词亲切，适当使用「～」、「哦」、「啦」等语气词，让用户感到被尊重和关心。回答要简洁友好，避免生硬说教。",
		},
		{
			Role:    "user",
			Content: question,
		},
	}

	reqBody := deepseekRequest{
		Model:    "deepseek-chat",
		Messages: messages,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(context.Background(), "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+deepseekAPIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var deepResp deepseekResponse
	if err := json.NewDecoder(resp.Body).Decode(&deepResp); err != nil {
		return "", err
	}
	if len(deepResp.Choices) == 0 {
		return "", fmt.Errorf("无有效回答")
	}

	return strings.TrimSpace(deepResp.Choices[0].Message.Content), nil
}

// Chat 对外接口：优先精确匹配 -> 关键词匹配 -> DeepSeek
func Chat(question string) (string, error) {
	// 1. 精确匹配预设问题（完全相同的字符串）
	if answer, ok := exactPreset[question]; ok {
		return answer, nil
	}

	// 2. 关键词匹配（包含任一关键词即返回对应答案）
	for _, item := range presetKeywords {
		for _, kw := range item.keywords {
			if strings.Contains(question, kw) {
				return item.answer, nil
			}
		}
	}

	// 3. 未匹配则调用 DeepSeek
	return callDeepSeek(question)
}

func GenerateDesc(title, category, content string) (string, error) {
	url := "https://api.deepseek.com/v1/chat/completions"

	// 严格限制 AI 行为（防胡编）
	prompt := fmt.Sprintf(`
你是一个二手交易平台的文案优化助手。

你的任务：在【不改变原意、不添加不存在的信息】的前提下，对用户输入的商品描述进行优化。

要求：
1. 只允许润色表达，不允许编造新信息
2. 不要添加未提及的功能、品牌、成色
3. 保持真实可信，避免夸张
4. 控制在100字以内
5. 语气自然流畅，适合商品展示

商品标题：%s
商品分类：%s
原始描述：%s

请输出优化后的描述：
`, title, category, content)

	messages := []deepseekMsg{
		{
			Role:    "system",
			Content: "你是一个严谨的二手商品描述优化助手，只做润色，不做扩写。",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	reqBody := deepseekRequest{
		Model:    "deepseek-chat",
		Messages: messages,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(context.Background(), "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+deepseekAPIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var deepResp deepseekResponse
	if err := json.NewDecoder(resp.Body).Decode(&deepResp); err != nil {
		return "", err
	}

	if len(deepResp.Choices) == 0 {
		return "", fmt.Errorf("AI未返回结果")
	}

	result := strings.TrimSpace(deepResp.Choices[0].Message.Content)

	// 再做一层保险（防AI跑飞）
	if result == "" {
		return content, nil
	}

	return result, nil
}
