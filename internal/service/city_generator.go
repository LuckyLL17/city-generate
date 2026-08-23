package service

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	"city-generator/internal/model"
)

// styleTpl 单一风格的模板词库
type styleTpl struct {
	Suffixes      []string
	Mottos        []string
	Terrains      []string
	Climates      []string
	Rivers        []string
	Resources     []string
	Ethnicities   []string
	Languages     []string
	Religions     []string
	Personalities []string
	Industries    []string
	Products      []string
	Partners      []string
	ExtTransports []string
	IntTransports []string
	Classes       []string
	ConflictCats  []string
	ConflictDescs []string
	Colors        []string
	Smells        []string
	Sounds        []string
	Events        []string
	Founders      []string
	NameFragments []string
}

var templates = map[string]*styleTpl{
	"medieval": {
		Suffixes:      []string{"堡", "城", "港", "关", "镇", "塔"},
		Mottos:        []string{"铁与血铸就荣光", "王冠之下，皆为尘土", "城墙之内即律法", "石墙终将铭记忠诚"},
		Terrains:      []string{"三面环山的河谷台地", "沿海丘陵，背后密林", "高耸悬崖之上的高原", "两河交汇的冲积平原"},
		Climates:      []string{"温带海洋性，多雨多雾", "大陆性，凛冬漫长", "地中海式，干暖分明"},
		Rivers:        []string{"青石河蜿蜒穿城", "银鳞川自北向南", "古渡口河分三支"},
		Resources:     []string{"铁矿与石灰岩", "上等橡木与花岗岩", "河砂金与陶土", "深林猎物与蜂蜜"},
		Ethnicities:   []string{"旧王国遗民", "北方游牧归化者", "沿海渔民氏族", "山地矿工家族"},
		Languages:     []string{"古王国通用语", "教会拉丁语变体", "商旅混合方言"},
		Religions:     []string{"圣光国教", "古老自然崇拜", "战神信仰"},
		Personalities: []string{"尚武而重诺", "虔诚且保守", "狡黠而务实", "好客却排外"},
		Industries:    []string{"兵器锻造", "羊毛纺织", "葡萄酒酿", "石雕工艺"},
		Products:      []string{"精钢长剑", "绣金挂毯", "陈年蜜酒", "彩绘玻璃窗"},
		Partners:      []string{"邻国自由市邦", "南方丝绸商队", "海外群岛联邦"},
		ExtTransports: []string{"王家驿道", "河运驳船", "海港商船"},
		IntTransports: []string{"鹅卵石主街", "陡峭石阶巷", "吊桥与城门"},
		Classes:       []string{"世袭贵族", "行会师傅", "自由市民", "农奴与佃户"},
		ConflictCats:  []string{"政治", "经济", "宗教", "军事"},
		ConflictDescs: []string{"贵族议会与新兴行会的权力之争", "国王征税令引发市民暴动", "国教与异端教派的清洗", "边境战备税压垮贫民"},
		Colors:        []string{"灰白石墙与赭红屋顶", "苔藓绿与铁锈红", "暮金与深紫"},
		Smells:        []string{"麦酒与炉烟", "马粪与湿羊毛", "焚香与铁锈"},
		Sounds:        []string{"晚钟悠鸣", "铁匠铺的叮当", "市集叫卖与马蹄"},
		Events: []string{
			"约{years}年前，{founder}在此筑城，{reason}",
			"其后{gap}年，爆发{disaster}",
			"再过{gap}年，{reform}推行，奠定今日格局",
		},
		Founders:      []string{"一群流亡骑士", "拓荒的航海者", "受封的边境伯爵", "逃避瘟疫的难民"},
		NameFragments: []string{"石", "铁", "金", "银", "云", "雾", "霜", "风", "雷", "森", "崖", "塔", "桥", "港"},
	},
	"cyberpunk": {
		Suffixes:      []string{"都市", "新城", "区", "枢纽", "节点", "矩阵"},
		Mottos:        []string{"数据即权力", "霓虹永不熄灭", "血肉可弃，代码永生", "在铬与雨中重生"},
		Terrains:      []string{"填海造陆的巨型平台", "废弃港口上搭建的垂直都市", "峡谷间的悬浮街区"},
		Climates:      []string{"永夜酸雨不断", "人工微气候失灵频发", "光污染下的恒定黄昏"},
		Rivers:        []string{"黑水排污渠横贯城区", "废弃工业河被霓虹照亮", "地下暗河承载冷链"},
		Resources:     []string{"稀土与晶体硅", "废旧仿生人零件", "黑市数据节点", "深海冷源"},
		Ethnicities:   []string{"基因改造市民", "数字流亡者", "仿生劳工阶层", "纯血旧人类"},
		Languages:     []string{"混合网络俚语", "企业标准通用语", "加密方言"},
		Religions:     []string{"算法崇拜", "赛博萨满", "无神论科技主义"},
		Personalities: []string{"犬儒而机敏", "冷酷却重义", "癫狂且上瘾", "隐忍与算计"},
		Industries:    []string{"神经接口制造", "义体改装", "数据掮客", "合成营养剂"},
		Products:      []string{"军用级义眼", "情感抑制芯片", "记忆备份胶囊", "霓虹涂料"},
		Partners:      []string{"轨道殖民地财团", "深海采矿区", "离岸数据自由邦"},
		ExtTransports: []string{"超导磁浮干线", "低轨穿梭机", "地下数据光缆"},
		IntTransports: []string{"立体空中步道", "气垫出租舱", "废弃电梯井黑市通道"},
		Classes:       []string{"企业高管层", "技术中产", "街头雇佣兵", "贫民窟无证居民"},
		ConflictCats:  []string{"经济", "政治", "文化", "环境"},
		ConflictDescs: []string{"财阀垄断引发数据暴动", "无证居民被强制迁移", "记忆黑客与隐私权之争", "酸雨导致水源 privatization 危机"},
		Colors:        []string{"霓虹紫与赛博青", "血锈红与铬银", "全息粉与故障黄"},
		Smells:        []string{"臭氧与合成油脂", "酸雨与燃烧的塑料", "廉价营养剂的金属味"},
		Sounds:        []string{"低频电流嗡鸣", "警用无人机的旋翼", "全息广告的循环叫卖"},
		Events: []string{
			"约{years}年前，{founder}建立此城，{reason}",
			"其后{gap}年，爆发{disaster}",
			"再过{gap}年，{reform}推行，奠定今日格局",
		},
		Founders:      []string{"流亡程序员集团", "拆解旧世界的企业", "地下黑客联盟", "逃离战区的基因难民"},
		NameFragments: []string{"霓", "芯", "铬", "矩阵", "光", "电", "脑", "网", "频", "霓", "赛", "波", "数据", "零"},
	},
	"steampunk": {
		Suffixes:      []string{"炉城", "汽镇", "坊", "港", "厂区", "枢纽"},
		Mottos:        []string{"蒸汽推动文明", "齿轮咬合命运", "黄铜与煤烟铸就未来", "气压之下，万物运转"},
		Terrains:      []string{"煤矿谷地上的工业都市", "河口三角洲的港口城邦", "高原台地的空中码头"},
		Climates:      []string{"煤烟笼罩的阴湿", "蒸汽白雾常年不散", "湿冷多雨的工业气候"},
		Rivers:        []string{"铁锈河被蒸汽染红", "运河网络纵横交错", "锅炉冷却水道穿城"},
		Resources:     []string{"优质无烟煤与黄铜", "深海原油与锡", "高原水力与橡胶", "稀有绝缘晶体"},
		Ethnicities:   []string{"工场主家族", "移民技工帮", "码头搬运工会", "工程师贵族"},
		Languages:     []string{"维多利亚式官话", "工场黑话", "航海术语方言"},
		Religions:     []string{"机械神教", "进步理性主义", "蒸汽异端"},
		Personalities: []string{"精明且重契约", "执拗而创新", "市侩却讲规矩", "狂热于发明"},
		Industries:    []string{"蒸汽引擎制造", "飞艇与钟表", "装甲列车", "黄铜器具"},
		Products:      []string{"高压蒸汽锅炉", "便携差分机", "黄铜自动人偶", "气压步枪"},
		Partners:      []string{"海外帝国殖民地", "北方煤铁联邦", "空中航线诸邦"},
		ExtTransports: []string{"蒸汽铁路干线", "飞艇港", "装甲蒸汽船"},
		IntTransports: []string{"蒸汽管道公交", "升降塔与蒸汽缆车", "蒸汽动力有轨马车"},
		Classes:       []string{"资本家工厂主", "工程师阶层", "熟练技工", "烟囱童工"},
		ConflictCats:  []string{"经济", "政治", "社会", "环境"},
		ConflictDescs: []string{"工会与工厂主的工时之争", "议会对选举权的拒斥", "童工惨剧点燃民愤", "煤烟污染引发肺病流行"},
		Colors:        []string{"黄铜金与煤烟黑", "铜绿与铁锈红", "蒸汽白与琥珀棕"},
		Smells:        []string{"机油与煤炭", "蒸汽与黄铜", "硫磺与焦糊"},
		Sounds:        []string{"汽笛长鸣", "齿轮咬合的咔哒", "活塞的沉闷冲击"},
		Events: []string{
			"约{years}年前，{founder}建炉立城，{reason}",
			"其后{gap}年，爆发{disaster}",
			"再过{gap}年，{reform}推行，奠定今日格局",
		},
		Founders:      []string{"流亡工程师公会", "淘煤的冒险商人", "退役的舰船长", "破产的贵族技师"},
		NameFragments: []string{"汽", "炉", "铜", "铁", "齿", "煤", "焰", "汞", "泵", "轴", "针", "阀", "蒸汽", "齿轮"},
	},
	"modern": {
		Suffixes:      []string{"市", "都会", "湾", "新区", "港", "城"},
		Mottos:        []string{"开放包容，创新致远", "速度定义未来", "连接世界，点亮生活", "宜居与效率并行"},
		Terrains:      []string{"河口三角洲的滨海都市", "内陆盆地的交通枢纽", "山地与海岸交错的组团城市"},
		Climates:      []string{"亚热带季风，四季分明", "温带海洋性，温和湿润", "高原山地气候，日照充足"},
		Rivers:        []string{"母亲河穿城入海", "两条运河在市中心交汇", "干涸旧河道改造为快速路"},
		Resources:     []string{"港口与航运区位", "近郊稀土与石英", "地热与太阳能", "高校人才储备"},
		Ethnicities:   []string{"多源移民都市人", "本地原住民后裔", "外籍技术移民", "流动人口劳动者"},
		Languages:     []string{"官方通用语", "商务英语", "多语混杂口语"},
		Religions:     []string{"世俗多元化", "本土民间信仰", "移民带来的多宗教并存"},
		Personalities: []string{"务实而开放", "高效却焦虑", "包容但疏离", "进取且功利"},
		Industries:    []string{"金融与科技服务", "高端制造与芯片", "文化创意与传媒", "港口物流"},
		Products:      []string{"智能手机终端", "金融衍生服务", "影视流媒体内容", "新能源汽车"},
		Partners:      []string{"国际自贸伙伴", "跨国供应链节点", "友好城市网络"},
		ExtTransports: []string{"高铁干线", "国际机场", "高速公路网与港口"},
		IntTransports: []string{"地铁与轻轨网络", "BRT快速公交", "共享单车与网约车"},
		Classes:       []string{"资本与高管阶层", "中产白领", "蓝领与服务者", "边缘流动人口"},
		ConflictCats:  []string{"经济", "社会", "环境", "文化"},
		ConflictDescs: []string{"房价暴涨逼走年轻人", "户籍门槛引发公平争议", "雾霾与垃圾分类之争", "本土与外来文化的摩擦"},
		Colors:        []string{"玻璃幕墙的蓝灰", "霓虹夜景的多彩", "沥青与绿化的对比"},
		Smells:        []string{"咖啡与快餐油烟", "汽车尾气与雨水", "地铁站的金属气味"},
		Sounds:        []string{"车流白噪音", "地铁报站与手机提示音", "施工机械的轰鸣"},
		Events: []string{
			"约{years}年前，{founder}开埠建市，{reason}",
			"其后{gap}年，经历{disaster}",
			"再过{gap}年，{reform}推行，奠定今日格局",
		},
		Founders:      []string{"一群开埠商人", "规划局与拓荒者", "回乡华侨投资者", "产业政策推动者"},
		NameFragments: []string{"光", "云", "海", "湾", "新", "智", "创", "通", "汇", "达", "都", "港", "滨", "科"},
	},
}

// Generator 城市生成引擎，基于风格模板与马尔可夫式造词。
// Generator 本身无状态，可被多个 goroutine 共享；每次生成都在独立的
// genScope 中持有一组私有随机状态，互不污染。
type Generator struct{}

func NewGenerator() *Generator { return &Generator{} }

// genScope 单次生成的作用域，持有该次生成专属的随机源与上下文。
// 它不会被并发访问：每次 Generate / RegenerateModule 都新建一个 genScope。
type genScope struct {
	rng   *rand.Rand
	seed  int64
	style string
	tpl   *styleTpl
}

// HashSeed 由城市名+风格得到稳定种子
func HashSeed(name, style string) int64 {
	h := int64(0)
	for _, c := range name + style {
		h = h*31 + int64(c)
	}
	if h < 0 {
		h = -h
	}
	return h
}

// Generate 生成完整城市；locked 中的模块将被跳过。
// 随机状态封装在本次调用局部的 genScope 中，调用结束即丢弃，
// 因此并发请求各自独立、互不污染。
func (g *Generator) Generate(name, style string, seed int64, locked []string) (*model.City, error) {
	tpl := templates[style]
	if tpl == nil {
		return nil, fmt.Errorf("不支持的风格: %s", style)
	}
	if seed == 0 {
		seed = HashSeed(name, style) ^ time.Now().UnixNano()
	}
	s := &genScope{
		rng:   rand.New(rand.NewSource(seed)),
		seed:  seed,
		style: style,
		tpl:   tpl,
	}
	lockedSet := toSet(locked)
	c := &model.City{Name: name, Style: style, Seed: seed}

	if !lockedSet["overview"] {
		s.genOverview(c)
	}
	if !lockedSet["geography"] {
		s.genGeography(c)
	}
	if !lockedSet["history"] {
		s.genHistory(c)
	}
	if !lockedSet["districts"] {
		s.genDistricts(c)
	}
	if !lockedSet["landmarks"] {
		s.genLandmarks(c)
	}
	if !lockedSet["residents"] {
		s.genResidents(c)
	}
	if !lockedSet["economy"] {
		s.genEconomy(c)
	}
	if !lockedSet["transport"] {
		s.genTransport(c)
	}
	if !lockedSet["social_classes"] {
		s.genSocialClasses(c)
	}
	if !lockedSet["current_conflicts"] {
		s.genConflicts(c)
	}
	if !lockedSet["atmosphere"] {
		s.genAtmosphere(c)
	}
	if c.Tags == "" {
		c.Tags = toJSON([]string{style, tagByPopulation(c.Population)})
	}
	return c, nil
}

// RegenerateModule 仅重新生成指定模块，保留其余字段。
// 每次调用构建独立的 genScope，与其它并发重生成请求互不干扰。
func (g *Generator) RegenerateModule(c *model.City, module string) error {
	tpl := templates[c.Style]
	if tpl == nil {
		return fmt.Errorf("不支持的风格: %s", c.Style)
	}
	s := &genScope{
		rng:   rand.New(rand.NewSource(c.Seed + int64(len(module))*97)),
		seed:  c.Seed,
		style: c.Style,
		tpl:   tpl,
	}
	switch module {
	case "overview":
		s.genOverview(c)
	case "geography":
		s.genGeography(c)
	case "history":
		s.genHistory(c)
	case "districts":
		s.genDistricts(c)
	case "landmarks":
		s.genLandmarks(c)
	case "residents":
		s.genResidents(c)
	case "economy":
		s.genEconomy(c)
	case "transport":
		s.genTransport(c)
	case "social_classes":
		s.genSocialClasses(c)
	case "current_conflicts":
		s.genConflicts(c)
	case "atmosphere":
		s.genAtmosphere(c)
	default:
		return fmt.Errorf("未知的模块: %s", module)
	}
	return nil
}

func (s *genScope) genOverview(c *model.City) {
	t := s.tpl
	aliasCount := 1 + s.rng.Intn(2)
	aliases := make([]string, 0, aliasCount)
	used := map[string]bool{}
	for i := 0; i < aliasCount; i++ {
		name := markovName(t.NameFragments, s.rng) + s.pick(t.Suffixes)
		if used[name] || name == c.Name {
			continue
		}
		used[name] = true
		aliases = append(aliases, name)
	}
	c.Aliases = toJSON(uniq(aliases))
	c.Motto = s.pick(t.Mottos)
	years := foundingYears(c.Seed)
	c.FoundedYear = fmt.Sprintf("约%d年前，由%s建立", years, s.pick(t.Founders))
	pop := (5 + s.rng.Intn(95)) * 10
	c.Population = fmt.Sprintf("约%d万", pop)
	area := (10 + s.rng.Intn(90))
	c.Area = fmt.Sprintf("约%d平方公里", area)
}

// foundingYears 由种子确定性推导建城年数，保证概况与历史一致
func foundingYears(seed int64) int {
	s := seed
	if s < 0 {
		s = -s
	}
	return 120 + int(s%580)
}

func (s *genScope) genGeography(c *model.City) {
	t := s.tpl
	c.Terrain = s.pick(t.Terrains)
	c.Climate = s.pick(t.Climates)
	c.Rivers = s.pick(t.Rivers)
	resCount := 1 + s.rng.Intn(2)
	c.Resources = toJSON(s.pickN(t.Resources, resCount))
}

func (s *genScope) genHistory(c *model.City) {
	t := s.tpl
	events := make([]model.HistoryEvent, 0, 3)
	baseYears := foundingYears(c.Seed)
	quarter := baseYears / 4
	if quarter < 10 {
		quarter = 10
	}
	gap1 := 10 + s.rng.Intn(quarter)
	gap2 := 10 + s.rng.Intn(quarter)
	disasterYears := baseYears - gap1
	reformYears := disasterYears - gap2
	if reformYears < 5 {
		reformYears = 5
	}
	reasons := []string{"自此开启了一段稳定的拓殖期", "奠定了城邦的最初版图", "引来四方人口汇聚"}
	disasters := []string{"一场大火", "瘟疫横行", "外族入侵", "饥荒与暴动"}
	consequences := []string{"城区被迫重建，格局大变", "人口骤减却催生新法", "促成城防与议会的诞生"}
	reforms := []string{"新行会法案", "城建总体规划", "区划重整方案"}
	events = append(events, model.HistoryEvent{
		Year:  fmt.Sprintf("约%d年前", baseYears),
		Title: "建城",
		Description: fillEvent(t.Events[0], map[string]string{
			"years": itoa(baseYears), "founder": s.pick(t.Founders), "reason": s.pick(reasons),
		}),
		Consequence: "人口开始聚居",
	})
	events = append(events, model.HistoryEvent{
		Year:  fmt.Sprintf("约%d年前", disasterYears),
		Title: "动荡",
		Description: fillEvent(t.Events[1], map[string]string{
			"years": itoa(baseYears), "gap": itoa(gap1), "disaster": s.pick(disasters),
		}),
		Consequence: s.pick(consequences),
	})
	events = append(events, model.HistoryEvent{
		Year:  fmt.Sprintf("约%d年前", reformYears),
		Title: "改革",
		Description: fillEvent(t.Events[2], map[string]string{
			"years": itoa(baseYears), "gap": itoa(gap2), "reform": s.pick(reforms),
		}),
		Consequence: "奠定今日行政与阶层格局",
	})
	c.History = toJSON(events)
}

func (s *genScope) genDistricts(c *model.City) {
	t := s.tpl
	count := 5 + s.rng.Intn(4)
	functions := []string{"最古老区域", "富人聚居区", "手工业集中地", "商业中心", "新兴工业区",
		"码头与仓储", "学府与文教", "平民聚居区", "军政中枢", "娱乐与红灯区"}
	districts := make([]model.District, 0, count)
	used := map[string]bool{}
	for i := 0; i < count; i++ {
		name := markovName(t.NameFragments, s.rng) + s.pick(t.Suffixes)
		for used[name] {
			name = markovName(t.NameFragments, s.rng) + s.pick(t.Suffixes)
		}
		used[name] = true
		districts = append(districts, model.District{
			Name: name, Function: s.pick(functions),
		})
	}
	c.Districts = toJSON(districts)
}

func (s *genScope) genLandmarks(c *model.City) {
	var districts []model.District
	if c.Districts != "" {
		_ = json.Unmarshal([]byte(c.Districts), &districts)
	}
	landmarks := make([]model.Landmark, 0, len(districts)*2+2)
	prefixes := []string{"大", "古", "新", "中央", "皇家", "旧", "圣"}
	types := []string{"广场", "塔楼", "教堂", "市场", "码头", "神殿", "车站", "博物馆", "歌剧院"}
	for _, d := range districts {
		n := 2 + s.rng.Intn(2)
		for i := 0; i < n; i++ {
			landmarks = append(landmarks, model.Landmark{
				Name:        s.pick(prefixes) + s.pick(types),
				Description: fmt.Sprintf("%s的标志性建筑，承载%s的记忆", d.Name, d.Function),
				District:    d.Name,
			})
		}
	}
	landmarks = append(landmarks, model.Landmark{
		Name: s.pick(prefixes) + "城门", Description: "全城的象征性入口", CityWide: true,
	})
	landmarks = append(landmarks, model.Landmark{
		Name: c.Name + "中央" + s.pick(types), Description: "贯穿全城的核心地标", CityWide: true,
	})
	c.Landmarks = toJSON(landmarks)
}

func (s *genScope) genResidents(c *model.City) {
	t := s.tpl
	r := model.Residents{
		Ethnicity:   s.pickN(t.Ethnicities, 1+s.rng.Intn(2)),
		Language:    s.pick(t.Languages),
		Religion:    s.pick(t.Religions),
		Personality: s.pickN(t.Personalities, 1+s.rng.Intn(2)),
	}
	c.Residents = toJSON(r)
}

func (s *genScope) genEconomy(c *model.City) {
	t := s.tpl
	resources := decodeStrings(c.Resources)
	pillar := s.pickN(t.Industries, 2)
	if len(resources) > 0 {
		pillar = append(pillar, "依托"+resources[0]+"的资源型产业")
	}
	e := model.Economy{
		PillarIndustries:  pillar,
		SpecialtyProducts: s.pickN(t.Products, 1+s.rng.Intn(2)),
		TradePartners:     s.pickN(t.Partners, 1+s.rng.Intn(2)),
	}
	c.Economy = toJSON(e)
}

func (s *genScope) genTransport(c *model.City) {
	t := s.tpl
	c.Transport = toJSON(model.Transport{
		External: s.pickN(t.ExtTransports, 1+s.rng.Intn(2)),
		Internal: s.pickN(t.IntTransports, 2),
	})
}

func (s *genScope) genSocialClasses(c *model.City) {
	t := s.tpl
	n := 3 + s.rng.Intn(2)
	classes := make([]model.SocialClass, 0, n)
	chosen := s.pickN(t.Classes, n)
	statuses := []string{"统治阶层", "中坚力量", "受压迫者", "新兴势力"}
	for i, name := range chosen {
		classes = append(classes, model.SocialClass{
			Name: name, Proportion: fmt.Sprintf("约%d%%", 40-i*10), Status: s.pick(statuses),
		})
	}
	c.SocialClasses = toJSON(classes)
}

func (s *genScope) genConflicts(c *model.City) {
	t := s.tpl
	n := 2 + s.rng.Intn(2)
	conflicts := make([]model.Conflict, 0, n)
	intensities := []string{"一触即发", "持续发酵", "暗流涌动", "已被压制"}
	for i := 0; i < n; i++ {
		conflicts = append(conflicts, model.Conflict{
			Category:  s.pick(t.ConflictCats),
			Title:     t.ConflictCats[i%len(t.ConflictCats)] + "张力",
			Desc:      s.pick(t.ConflictDescs),
			Intensity: s.pick(intensities),
		})
	}
	c.CurrentConflicts = toJSON(conflicts)
}

func (s *genScope) genAtmosphere(c *model.City) {
	t := s.tpl
	c.Atmosphere = toJSON(model.Atmosphere{
		Color: s.pick(t.Colors),
		Smell: s.pick(t.Smells),
		Sound: s.pick(t.Sounds),
	})
}

// markovName 基于词元片段以2-gram马尔可夫链拼造新词
func markovName(fragments []string, rng *rand.Rand) string {
	if len(fragments) == 0 {
		return ""
	}
	chain := buildChain(fragments, 2)
	maxLen := 6
	var b strings.Builder
	key := chainStart(chain, rng)
	for i := 0; i < maxLen; i++ {
		b.WriteString(key)
		nexts, ok := chain[key]
		if !ok || len(nexts) == 0 {
			break
		}
		key = nexts[rng.Intn(len(nexts))]
	}
	out := b.String()
	if out == "" {
		out = fragments[rng.Intn(len(fragments))]
	}
	return out
}

func buildChain(samples []string, order int) map[string][]string {
	chain := map[string][]string{}
	for _, s := range samples {
		runes := []rune(s)
		for i := 0; i+order <= len(runes); i++ {
			key := string(runes[i : i+order])
			var next string
			if i+order < len(runes) {
				next = string(runes[i+order])
			}
			chain[key] = append(chain[key], next)
		}
	}
	return chain
}

func chainStart(chain map[string][]string, rng *rand.Rand) string {
	// 不能依赖 map 迭代顺序选起点：Go 的 map 迭代是随机的，
	// 会使相同种子的生成结果不可复现。这里收集 key 并稳定排序，
	// 再由 rng 选定索引，保证确定性且与种子相关联。
	keys := make([]string, 0, len(chain))
	for k := range chain {
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return ""
	}
	sort.Strings(keys)
	return keys[rng.Intn(len(keys))]
}

// --- 工具函数 ---

// pick 从词池中随机取一个（genScope 内调用）。
func (s *genScope) pick(pool []string) string {
	if len(pool) == 0 {
		return ""
	}
	return pool[s.rng.Intn(len(pool))]
}

// pickN 从词池中无重复地取 n 个（genScope 内调用）。
func (s *genScope) pickN(pool []string, n int) []string {
	if n > len(pool) {
		n = len(pool)
	}
	perm := s.rng.Perm(len(pool))
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, pool[perm[i]])
	}
	return out
}

func toSet(items []string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, s := range items {
		m[s] = true
	}
	return m
}

func uniq(items []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, s := range items {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func toJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

func decodeStrings(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	_ = json.Unmarshal([]byte(s), &out)
	return out
}

func fillEvent(tpl string, vars map[string]string) string {
	for k, v := range vars {
		tpl = strings.ReplaceAll(tpl, "{"+k+"}", v)
	}
	return tpl
}

func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}

func tagByPopulation(pop string) string {
	if pop == "" {
		return "未知规模"
	}
	if strings.Contains(pop, "万") {
		return "中小型城市"
	}
	return "城镇级"
}
