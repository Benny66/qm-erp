package database

import (
	"log"

	"qm-erp/models"
)

// builtinTemplate 内置工序模板定义。
type builtinTemplate struct {
	Code  string
	Name  string
	Line  string
	Steps []builtinStep
}

type builtinStep struct {
	Name      string
	KeyStep   bool
	TriggerQC bool
	StdHours  float64
	Params    []builtinParam
}

type builtinParam struct {
	Name     string
	Unit     string
	Min      float64
	Max      float64
	Required bool
}

// builtinTemplates 三套内置工艺（PRD 1.2 行业通行工艺链，参数为工艺标准值，实际以工厂为准）。
var builtinTemplates = []builtinTemplate{
	{
		Code: "PT001",
		Name: "盐渍梅坯标准工艺",
		Line: models.LinePlumBillet,
		Steps: []builtinStep{
			{Name: "挑选分级", KeyStep: true, StdHours: 2},
			{Name: "清洗", StdHours: 1},
			{Name: "入池盐渍", KeyStep: true, TriggerQC: true, StdHours: 8, Params: []builtinParam{
				{Name: "食盐用量", Unit: "%", Min: 20, Max: 25, Required: true},
				{Name: "盐水浓度", Unit: "°Bé", Min: 18, Max: 26, Required: true},
				{Name: "果实浸没深度", Unit: "cm", Min: 5, Max: 50, Required: true},
			}},
			{Name: "翻池", StdHours: 2, Params: []builtinParam{
				{Name: "翻池间隔", Unit: "天", Min: 2, Max: 3, Required: true},
			}},
			{Name: "腌渍", KeyStep: true, StdHours: 720, Params: []builtinParam{
				{Name: "渍期", Unit: "天", Min: 25, Max: 35, Required: true},
			}},
			{Name: "出池曝晒", StdHours: 48},
			{Name: "回软", StdHours: 96, Params: []builtinParam{
				{Name: "堆放时长", Unit: "天", Min: 4, Max: 5, Required: true},
			}},
			{Name: "复晒", StdHours: 24},
			{Name: "分级", TriggerQC: true, StdHours: 4, Params: []builtinParam{
				{Name: "梅坯水分", Unit: "%", Min: 20, Max: 24, Required: true},
			}},
			{Name: "包装", StdHours: 4, Params: []builtinParam{
				{Name: "单袋净重", Unit: "kg", Min: 20, Max: 30, Required: true},
			}},
			{Name: "梅坯入库", StdHours: 1},
		},
	},
	{
		Code: "PT002",
		Name: "凉果蜜饯标准工艺",
		Line: models.LinePreserved,
		Steps: []builtinStep{
			{Name: "原料处理（脱盐）", KeyStep: true, TriggerQC: true, StdHours: 24, Params: []builtinParam{
				{Name: "换水次数", Unit: "次", Min: 4, Max: 5, Required: true},
				{Name: "脱盐后盐度", Unit: "%", Min: 0, Max: 2, Required: true},
			}},
			{Name: "晾晒", StdHours: 8},
			{Name: "糖渍", KeyStep: true, StdHours: 720, Params: []builtinParam{
				{Name: "糖度", Unit: "%", Min: 22, Max: 28, Required: true},
			}},
			{Name: "干燥", KeyStep: true, TriggerQC: true, StdHours: 12, Params: []builtinParam{
				{Name: "成品水分", Unit: "%", Min: 18, Max: 22, Required: true},
			}},
			{Name: "修整去核压片", StdHours: 8},
			{Name: "X 光异物检测", KeyStep: true, TriggerQC: true, StdHours: 2},
			{Name: "内包装", KeyStep: true, StdHours: 8},
			{Name: "中包/外包", StdHours: 4},
			{Name: "成品入库", StdHours: 1},
		},
	},
	{
		Code: "PT003",
		Name: "青梅果酒标准工艺",
		Line: models.LineWine,
		Steps: []builtinStep{
			{Name: "挑选", StdHours: 2},
			{Name: "清洗去核", StdHours: 4},
			{Name: "破碎", StdHours: 2},
			{Name: "糖酸调整", KeyStep: true, TriggerQC: true, StdHours: 4, Params: []builtinParam{
				{Name: "糖度", Unit: "%", Min: 22, Max: 24, Required: true},
				{Name: "酸度", Unit: "g/L", Min: 6, Max: 9, Required: true},
			}},
			{Name: "发酵", KeyStep: true, StdHours: 240, Params: []builtinParam{
				{Name: "发酵温度", Unit: "℃", Min: 23, Max: 25, Required: true},
				{Name: "发酵时长", Unit: "天", Min: 7, Max: 11, Required: true},
			}},
			{Name: "过滤勾调", KeyStep: true, TriggerQC: true, StdHours: 8, Params: []builtinParam{
				{Name: "酒精度", Unit: "%vol", Min: 16, Max: 60, Required: true},
			}},
			{Name: "澄清", StdHours: 48},
			{Name: "陈酿", KeyStep: true, StdHours: 4320, Params: []builtinParam{
				{Name: "陈酿期", Unit: "月", Min: 6, Max: 36, Required: true},
			}},
			{Name: "灌装", StdHours: 8},
		},
	},
}

// seedBuiltinProcessTemplates 幂等写入三套内置模板；已存在任一内置模板则跳过。
func seedBuiltinProcessTemplates() {
	var count int64
	if err := DB.Model(&models.ProcessTemplate{}).Where("builtin = ?", true).Count(&count).Error; err != nil {
		log.Printf("检查内置工序模板失败，跳过: %v", err)
		return
	}
	if count > 0 {
		return
	}
	for _, tpl := range builtinTemplates {
		t := models.ProcessTemplate{
			Code:    tpl.Code,
			Name:    tpl.Name,
			Line:    tpl.Line,
			Version: 1,
			Status:  models.ProcessStatusEffective,
			Builtin: true,
			Remark:  "系统内置工艺模板（PRD 1.2 行业通行工艺）",
		}
		if err := DB.Create(&t).Error; err != nil {
			log.Printf("写入内置工序模板 %s 失败: %v", tpl.Name, err)
			return
		}
		for i, step := range tpl.Steps {
			s := models.ProcessStep{
				TemplateID: t.ID,
				Seq:        i + 1,
				Name:       step.Name,
				KeyStep:    step.KeyStep,
				TriggerQC:  step.TriggerQC,
				StdHours:   step.StdHours,
			}
			if err := DB.Create(&s).Error; err != nil {
				log.Printf("写入工序 %s 失败: %v", step.Name, err)
				return
			}
			for _, p := range step.Params {
				param := models.ProcessParam{
					TemplateID: t.ID,
					StepID:     s.ID,
					Name:       p.Name,
					Unit:       p.Unit,
					MinValue:   p.Min,
					MaxValue:   p.Max,
					Required:   p.Required,
				}
				if err := DB.Create(&param).Error; err != nil {
					log.Printf("写入工序参数 %s 失败: %v", p.Name, err)
					return
				}
			}
		}
	}
	log.Printf("已初始化 3 套内置工序模板")
}
