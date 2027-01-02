// Package i18n provides lightweight localization for the Plutus TUI.
package i18n

// Locale identifies a supported language.
type Locale string

const (
	LocaleEN   Locale = "en"
	LocalePTBR Locale = "pt-BR"
)

// Key identifies a translatable string.
type Key string

const (
	MainMenuSubtitle              Key = "main_menu.subtitle"
	StocksName                    Key = "stocks.name"
	MainMenuQuit                  Key = "main_menu.quit"
	StocksSubtitle                Key = "stocks.subtitle"
	StocksColumnAsset             Key = "stocks.column.asset"
	StocksColumnClass             Key = "stocks.column.class"
	StocksColumnQty               Key = "stocks.column.qty"
	StocksColumnAvgPrice          Key = "stocks.column.avg_price"
	StocksColumnPrice             Key = "stocks.column.price"
	StocksColumnVariation         Key = "stocks.column.variation"
	StocksLoading                 Key = "stocks.loading"
	StocksEmpty                   Key = "stocks.empty"
	StocksTotal                   Key = "stocks.total"
	StocksFixedIncome             Key = "stocks.fixed_income"
	AllocationName                Key = "allocation.name"
	AllocationSubtitle            Key = "allocation.subtitle"
	AllocationTotal               Key = "allocation.total"
	AllocationTarget              Key = "allocation.target"
	UserSubtitle                  Key = "user.subtitle"
	UserName                      Key = "user.name"
	UsersLoading                  Key = "user.loading"
	UsersEmpty                    Key = "user.empty"
	APIUnreachable                Key = "api.unreachable"
	APIUnreachableHint            Key = "api.unreachable_hint"
	ProfileSubtitle               Key = "profile.subtitle"
	ProfileName                   Key = "profile.name"
	ProfileSaving                 Key = "profile.saving"
	MainMenuUser                  Key = "main_menu.user"
	ProfileConservative           Key = "profile.conservative"
	ProfileBalanced               Key = "profile.balanced"
	ProfileCustom                 Key = "profile.custom"
	CustomTitle                   Key = "custom.title"
	CustomGroup                   Key = "custom.group"
	CustomTotal                   Key = "custom.total"
	CustomOver                    Key = "custom.over"
	CustomMissing                 Key = "custom.missing"
	CustomAdjust                  Key = "custom.adjust"
	CustomSave                    Key = "custom.save"
	CustomEdit                    Key = "custom.edit"
	ProfileAggressive             Key = "profile.aggressive"
	MainMenuProfile               Key = "main_menu.profile"
	AllocationDetailSubtitle      Key = "allocation.detail.subtitle"
	AllocationColumnValue         Key = "allocation.column.value"
	AllocationColumnShare         Key = "allocation.column.share"
	AllocationColumnTargetShare   Key = "allocation.column.target_share"
	AllocationEmpty               Key = "allocation.empty"
	AllocationGroupStocks         Key = "allocation.group.stocks"
	AllocationGroupFIIs           Key = "allocation.group.fiis"
	AllocationGroupFixedIncome    Key = "allocation.group.fixed_income"
	AllocationGroupTreasure       Key = "allocation.group.treasure"
	AllocationGroupInternational  Key = "allocation.group.international"
	AllocationGroupCrypto         Key = "allocation.group.crypto"
	AllocationGroupOther          Key = "allocation.group.other"
	KeysUp                        Key = "keys.up"
	KeysDown                      Key = "keys.down"
	KeysOpen                      Key = "keys.open"
	KeysQuit                      Key = "keys.quit"
	KeysBack                      Key = "keys.back"
	KeysReload                    Key = "keys.reload"
	KeysEdit                      Key = "keys.edit"
	KeysSave                      Key = "keys.save"
	KeysIncrease                  Key = "keys.increase"
	KeysDecrease                  Key = "keys.decrease"
	KeysSwitch                    Key = "keys.switch"
	KeysLiquidate                 Key = "keys.liquidate"
	KeysConfirm                   Key = "keys.confirm"
	KeysCancel                    Key = "keys.cancel"
	EditAssetSubtitle             Key = "edit_asset.subtitle"
	EditAssetCurrentQuantity      Key = "edit_asset.current_quantity"
	EditAssetQuantity             Key = "edit_asset.quantity"
	EditAssetPrice                Key = "edit_asset.price"
	EditAssetAveragePrice         Key = "edit_asset.average_price"
	EditAssetInvestedValue        Key = "edit_asset.invested_value"
	EditAssetSaving               Key = "edit_asset.saving"
	EditAssetInvalidQuantity      Key = "edit_asset.invalid_quantity"
	EditAssetInvalidPrice         Key = "edit_asset.invalid_price"
	EditAssetInvalidAveragePrice  Key = "edit_asset.invalid_average_price"
	EditAssetInvalidInvestedValue Key = "edit_asset.invalid_invested_value"
	EditAssetLiquidatePrompt      Key = "edit_asset.liquidate_prompt"
	EditAssetLiquidateHint        Key = "edit_asset.liquidate_hint"
	OverviewTotal                 Key = "overview.total"
	OverviewInvested              Key = "overview.invested"
	OverviewGain                  Key = "overview.gain"
	OverviewNext                  Key = "overview.next"
	HomeTrendDays                 Key = "home.trend_days"
	HomeTrendDaysShort            Key = "home.trend_days_short"
	HomeTrendLast30               Key = "home.trend_last30"
	HomeSinceYesterday            Key = "home.since_yesterday"
	HomeOneDayShort               Key = "home.one_day_short"
	HomeSinceDate                 Key = "home.since_date"
	HomeDateLayout                Key = "home.date_layout"
	HomeBest                      Key = "home.best"
	HomeWorst                     Key = "home.worst"
	AddAssetName                  Key = "add_asset.name"
	AddAssetSymbol                Key = "add_asset.symbol"
	AddAssetQuantity              Key = "add_asset.quantity"
	AddAssetTotal                 Key = "add_asset.total"
	AddAssetType                  Key = "add_asset.type"
	AddAssetExposure              Key = "add_asset.exposure"
	AddAssetNew                   Key = "add_asset.new"
	AddAssetHeld                  Key = "add_asset.held"
	AddAssetUnitPrice             Key = "add_asset.unit_price"
	AddAssetMarket                Key = "add_asset.market"
	AddAssetSaving                Key = "add_asset.saving"
	AddAssetInvalidSymbol         Key = "add_asset.invalid_symbol"
	AddAssetInvalidQuantity       Key = "add_asset.invalid_quantity"
	AddAssetInvalidTotal          Key = "add_asset.invalid_total"
	KeysAdd                       Key = "keys.add"
	KeysPick                      Key = "keys.pick"
	KeysNextField                 Key = "keys.next_field"
	KeysChangeType                Key = "keys.change_type"
	GrowthName                    Key = "growth.name"
	GrowthRangeMonth              Key = "growth.range.month"
	GrowthRangeHalfYear           Key = "growth.range.half_year"
	GrowthRangeYear               Key = "growth.range.year"
	GrowthRangeAll                Key = "growth.range.all"
	GrowthRange                   Key = "growth.range"
	GrowthValueChange             Key = "growth.value_change"
	GrowthNewInvestment           Key = "growth.new_investment"
	GrowthAssetGrowth             Key = "growth.asset_growth"
	GrowthLegendValue             Key = "growth.legend.value"
	GrowthLegendContributed       Key = "growth.legend.contributed"
	GrowthEmpty                   Key = "growth.empty"
	GrowthSinglePoint             Key = "growth.single_point"
	OverviewOnTarget              Key = "overview.on_target"
	AllocationAssetCount          Key = "allocation.asset_count"
	AllocationDetailInvested      Key = "allocation.detail.invested"
	AllocationDetailNoQuote       Key = "allocation.detail.no_quote"
	AllocationColumnNow           Key = "allocation.column.now"
	AllocationColumnGoal          Key = "allocation.column.goal"
	AllocationModeGroup           Key = "allocation.mode.group"
	AllocationModeType            Key = "allocation.mode.type"
	AllocationColumnAssets        Key = "allocation.column.assets"
	AllocationColumnReturn        Key = "allocation.column.return"
	AllocationColumnAmount        Key = "allocation.column.amount"
	AssetTypeETFs                 Key = "asset_type.etfs"
	AssetTypeStocks               Key = "asset_type.stocks"
	AssetTypeFIIs                 Key = "asset_type.fiis"
	AssetTypeFixedIncome          Key = "asset_type.fixed_income"
	AssetTypeTreasure             Key = "asset_type.treasure"
	AssetTypeBDRs                 Key = "asset_type.bdrs"
	AssetTypeCrypto               Key = "asset_type.crypto"
	KeysByGroup                   Key = "keys.by_group"
	StocksColumnTotal             Key = "stocks.column.total"
	HoldingsSortOriginal          Key = "holdings.sort.original"
	HoldingsSortClass             Key = "holdings.sort.class"
	HoldingsSortName              Key = "holdings.sort.name"
	HoldingsSortTotal             Key = "holdings.sort.total"
	HoldingsSortGain              Key = "holdings.sort.gain"
	HoldingsSortGainPct           Key = "holdings.sort.gain_pct"
	HoldingsSortedBy              Key = "holdings.sorted_by"
	KeysByType                    Key = "keys.by_type"
	ProfileCurrent                Key = "profile.current"
)

var messages = map[Locale]map[Key]string{
	LocaleEN: {
		MainMenuSubtitle:              "Overview",
		StocksName:                    "Holdings",
		MainMenuQuit:                  "Quit",
		StocksSubtitle:                "Holdings",
		StocksColumnAsset:             "Asset",
		StocksColumnClass:             "Class",
		StocksColumnQty:               "Qty",
		StocksColumnAvgPrice:          "Avg Price",
		StocksColumnPrice:             "Price",
		StocksColumnVariation:         "Variation (R$ / %)",
		StocksLoading:                 "Loading symbols...",
		StocksEmpty:                   "No assets yet. Press a to add one.",
		StocksTotal:                   "Total",
		StocksFixedIncome:             "Fixed Income",
		AllocationName:                "Allocation",
		AllocationSubtitle:            "Allocation",
		AllocationTotal:               "Total",
		AllocationTarget:              "Target",
		UserSubtitle:                  "Choose a user",
		UserName:                      "User",
		UsersLoading:                  "Loading users...",
		UsersEmpty:                    "No users found.",
		APIUnreachable:                "Can't reach the Plutus API at %s.",
		APIUnreachableHint:            "Start it with make server, then press r to try again.",
		ProfileSubtitle:               "Investor profile",
		ProfileName:                   "Profile",
		ProfileSaving:                 "Saving...",
		MainMenuUser:                  "Switch user",
		ProfileConservative:           "Conservative",
		ProfileBalanced:               "Balanced",
		ProfileCustom:                 "Custom",
		CustomTitle:                   "Custom profile",
		CustomGroup:                   "Group",
		CustomTotal:                   "Total",
		CustomOver:                    "%d%% over",
		CustomMissing:                 "%d%% missing",
		CustomAdjust:                  "±1",
		CustomSave:                    "save",
		CustomEdit:                    "edit targets",
		ProfileAggressive:             "Aggressive",
		MainMenuProfile:               "Switch profile",
		AllocationDetailSubtitle:      "Assets in group",
		AllocationColumnValue:         "Value",
		AllocationColumnShare:         "Share",
		AllocationColumnTargetShare:   "Target Share",
		AllocationEmpty:               "No assets to display.",
		AllocationGroupStocks:         "Brazilian Stocks",
		AllocationGroupFIIs:           "FIIs",
		AllocationGroupFixedIncome:    "Fixed Income",
		AllocationGroupTreasure:       "Treasure",
		AllocationGroupInternational:  "International",
		AllocationGroupCrypto:         "Crypto",
		AllocationGroupOther:          "Other",
		KeysUp:                        "up",
		KeysDown:                      "down",
		KeysOpen:                      "open",
		KeysQuit:                      "quit",
		KeysBack:                      "back",
		KeysReload:                    "reload",
		KeysEdit:                      "edit",
		KeysSave:                      "save",
		KeysIncrease:                  "increase",
		KeysDecrease:                  "decrease",
		KeysSwitch:                    "switch",
		KeysLiquidate:                 "liquidate",
		KeysConfirm:                   "confirm",
		KeysCancel:                    "cancel",
		EditAssetSubtitle:             "Edit asset",
		EditAssetCurrentQuantity:      "Current quantity",
		EditAssetQuantity:             "Quantity",
		EditAssetPrice:                "Price (R$)",
		EditAssetAveragePrice:         "Avg Price (R$)",
		EditAssetInvestedValue:        "Invested Value (R$)",
		EditAssetSaving:               "Saving...",
		EditAssetInvalidQuantity:      "Invalid quantity",
		EditAssetInvalidPrice:         "Invalid price",
		EditAssetInvalidAveragePrice:  "Invalid avg price",
		EditAssetInvalidInvestedValue: "Invalid invested value",
		EditAssetLiquidatePrompt:      "Liquidate this fixed income asset and remove it from the portfolio?",
		EditAssetLiquidateHint:        "Press enter to confirm or esc to cancel.",
		OverviewTotal:                 "Total value",
		OverviewInvested:              "Invested",
		OverviewGain:                  "Gain",
		OverviewNext:                  "Next contribution",
		HomeTrendDays:                 "30 days",
		HomeTrendDaysShort:            "30d",
		HomeTrendLast30:               "last 30 days",
		HomeSinceYesterday:            "since yesterday",
		HomeOneDayShort:               "1d",
		HomeSinceDate:                 "since %s",
		HomeDateLayout:                "01/02",
		HomeBest:                      "Best",
		HomeWorst:                     "Worst",
		AddAssetName:                  "Add asset",
		AddAssetSymbol:                "Asset",
		AddAssetQuantity:              "Quantity",
		AddAssetTotal:                 "Total paid (R$)",
		AddAssetType:                  "Type",
		AddAssetExposure:              "Exposure",
		AddAssetNew:                   "New asset: pick its type below.",
		AddAssetHeld:                  "held",
		AddAssetUnitPrice:             "Unit price",
		AddAssetMarket:                "market",
		AddAssetSaving:                "Saving...",
		AddAssetInvalidSymbol:         "Enter an asset symbol",
		AddAssetInvalidQuantity:       "Quantity must be a whole number above zero",
		AddAssetInvalidTotal:          "Total paid must be above zero",
		KeysAdd:                       "add",
		KeysPick:                      "pick",
		KeysNextField:                 "next field",
		KeysChangeType:                "change",
		GrowthName:                    "Growth",
		GrowthRangeMonth:              "1M",
		GrowthRangeHalfYear:           "6M",
		GrowthRangeYear:               "1Y",
		GrowthRangeAll:                "All",
		GrowthRange:                   "range",
		GrowthValueChange:             "Change in value",
		GrowthNewInvestment:           "New investment",
		GrowthAssetGrowth:             "Asset growth",
		GrowthLegendValue:             "value",
		GrowthLegendContributed:       "invested",
		GrowthEmpty:                   "History starts being recorded today. Check back tomorrow.",
		GrowthSinglePoint:             "The chart appears once there are two days of history.",
		OverviewOnTarget:              "Every class is within 1 pt of its target.",
		AllocationAssetCount:          "assets: %d",
		AllocationDetailInvested:      "invested",
		AllocationDetailNoQuote:       "no quote, valued at cost",
		AllocationColumnNow:           "now",
		AllocationColumnGoal:          "target",
		AllocationModeGroup:           "By group",
		AllocationModeType:            "By type",
		AllocationColumnAssets:        "assets",
		AllocationColumnReturn:        "return",
		AllocationColumnAmount:        "value",
		AssetTypeETFs:                 "ETFs",
		AssetTypeStocks:               "Brazilian Stocks",
		AssetTypeFIIs:                 "FIIs",
		AssetTypeFixedIncome:          "Fixed income",
		AssetTypeTreasure:             "Treasure",
		AssetTypeBDRs:                 "BDRs",
		AssetTypeCrypto:               "Crypto",
		KeysByGroup:                   "by group",
		StocksColumnTotal:             "Total",
		HoldingsSortOriginal:          "original order",
		HoldingsSortClass:             "class",
		HoldingsSortName:              "name",
		HoldingsSortTotal:             "total",
		HoldingsSortGain:              "gain",
		HoldingsSortGainPct:           "% gain",
		HoldingsSortedBy:              "by %s",
		KeysByType:                    "by type",
		ProfileCurrent:                "current",
	},
	LocalePTBR: {
		MainMenuSubtitle:              "Visão geral",
		StocksName:                    "Carteira",
		MainMenuQuit:                  "Sair",
		StocksSubtitle:                "Carteira",
		StocksColumnAsset:             "Ativo",
		StocksColumnClass:             "Classe",
		StocksColumnQty:               "Qtd",
		StocksColumnAvgPrice:          "Preço Médio",
		StocksColumnPrice:             "Preço",
		StocksColumnVariation:         "Variação (R$ / %)",
		StocksLoading:                 "Carregando cotações...",
		StocksEmpty:                   "Nenhum ativo ainda. Pressione a para adicionar.",
		StocksTotal:                   "Total",
		StocksFixedIncome:             "Renda Fixa",
		AllocationName:                "Alocação",
		AllocationSubtitle:            "Alocação",
		AllocationTotal:               "Total",
		AllocationTarget:              "Meta",
		UserSubtitle:                  "Escolha um usuário",
		UserName:                      "Usuário",
		UsersLoading:                  "Carregando usuários...",
		UsersEmpty:                    "Nenhum usuário encontrado.",
		APIUnreachable:                "Não foi possível conectar à API do Plutus em %s.",
		APIUnreachableHint:            "Inicie-a com make server e pressione r para tentar de novo.",
		ProfileSubtitle:               "Perfil de investidor",
		ProfileName:                   "Perfil",
		ProfileSaving:                 "Salvando...",
		MainMenuUser:                  "Trocar usuário",
		ProfileConservative:           "Conservador",
		ProfileBalanced:               "Moderado",
		ProfileCustom:                 "Personalizado",
		CustomTitle:                   "Perfil personalizado",
		CustomGroup:                   "Grupo",
		CustomTotal:                   "Total",
		CustomOver:                    "%d%% acima",
		CustomMissing:                 "faltam %d%%",
		CustomAdjust:                  "±1",
		CustomSave:                    "salvar",
		CustomEdit:                    "editar metas",
		ProfileAggressive:             "Arrojado",
		MainMenuProfile:               "Trocar perfil",
		AllocationDetailSubtitle:      "Ativos do grupo",
		AllocationColumnValue:         "Valor",
		AllocationColumnShare:         "Participação",
		AllocationColumnTargetShare:   "Meta",
		AllocationEmpty:               "Nenhum ativo para exibir.",
		AllocationGroupStocks:         "Ações Brasil",
		AllocationGroupFIIs:           "FIIs",
		AllocationGroupFixedIncome:    "Renda Fixa",
		AllocationGroupTreasure:       "Tesouro",
		AllocationGroupInternational:  "Internacional", //nolint:misspell // Portuguese
		AllocationGroupCrypto:         "Cripto",
		AllocationGroupOther:          "Outros",
		KeysUp:                        "cima",
		KeysDown:                      "baixo",
		KeysOpen:                      "abrir",
		KeysQuit:                      "sair",
		KeysBack:                      "voltar",
		KeysReload:                    "recarregar",
		KeysEdit:                      "editar",
		KeysSave:                      "salvar",
		KeysIncrease:                  "aumentar",
		KeysDecrease:                  "diminuir",
		KeysSwitch:                    "trocar",
		KeysLiquidate:                 "liquidar",
		KeysConfirm:                   "confirmar",
		KeysCancel:                    "cancelar",
		EditAssetSubtitle:             "Editar ativo",
		EditAssetCurrentQuantity:      "Quantidade atual",
		EditAssetQuantity:             "Quantidade",
		EditAssetPrice:                "Preço (R$)",
		EditAssetAveragePrice:         "Preço Médio (R$)",
		EditAssetInvestedValue:        "Valor Investido (R$)",
		EditAssetSaving:               "Salvando...",
		EditAssetInvalidQuantity:      "Quantidade inválida",
		EditAssetInvalidPrice:         "Preço inválido",
		EditAssetInvalidAveragePrice:  "Preço médio inválido",
		EditAssetInvalidInvestedValue: "Valor investido inválido",
		EditAssetLiquidatePrompt:      "Liquidar este ativo de renda fixa e removê-lo do portfólio?",
		EditAssetLiquidateHint:        "Pressione enter para confirmar ou esc para cancelar.",
		OverviewTotal:                 "Patrimônio",
		OverviewInvested:              "Investido",
		OverviewGain:                  "Resultado",
		OverviewNext:                  "Próximo aporte",
		HomeTrendDays:                 "30 dias",
		HomeTrendDaysShort:            "30d",
		HomeTrendLast30:               "últimos 30 dias",
		HomeSinceYesterday:            "desde ontem",
		HomeOneDayShort:               "1d",
		HomeSinceDate:                 "desde %s",
		HomeDateLayout:                "02/01",
		HomeBest:                      "Melhor",
		HomeWorst:                     "Pior",
		AddAssetName:                  "Adicionar ativo",
		AddAssetSymbol:                "Ativo",
		AddAssetQuantity:              "Quantidade",
		AddAssetTotal:                 "Total pago (R$)",
		AddAssetType:                  "Tipo",
		AddAssetExposure:              "Exposição",
		AddAssetNew:                   "Ativo novo: escolha o tipo abaixo.",
		AddAssetHeld:                  "na carteira",
		AddAssetUnitPrice:             "Preço unitário",
		AddAssetMarket:                "mercado",
		AddAssetSaving:                "Salvando...",
		AddAssetInvalidSymbol:         "Informe o código do ativo",
		AddAssetInvalidQuantity:       "A quantidade deve ser um número inteiro maior que zero",
		AddAssetInvalidTotal:          "O total pago deve ser maior que zero",
		KeysAdd:                       "adicionar",
		KeysPick:                      "escolher",
		KeysNextField:                 "próximo campo",
		KeysChangeType:                "alterar",
		GrowthName:                    "Evolução",
		GrowthRangeMonth:              "1M",
		GrowthRangeHalfYear:           "6M",
		GrowthRangeYear:               "1A",
		GrowthRangeAll:                "Tudo",
		GrowthRange:                   "período",
		GrowthValueChange:             "Variação",
		GrowthNewInvestment:           "Aportes",
		GrowthAssetGrowth:             "Valorização",
		GrowthLegendValue:             "patrimônio",
		GrowthLegendContributed:       "aportado",
		GrowthEmpty:                   "O histórico começa a ser registrado hoje. Volte amanhã.",
		GrowthSinglePoint:             "O gráfico aparece quando houver dois dias de histórico.",
		OverviewOnTarget:              "Todas as classes estão a 1 pt da meta.",
		AllocationAssetCount:          "ativos: %d",
		AllocationDetailInvested:      "investido",
		AllocationDetailNoQuote:       "sem cotação, valorizado a custo",
		AllocationColumnNow:           "atual",
		AllocationColumnGoal:          "meta",
		AllocationModeGroup:           "Por grupo",
		AllocationModeType:            "Por tipo",
		AllocationColumnAssets:        "ativos",
		AllocationColumnReturn:        "resultado",
		AllocationColumnAmount:        "valor",
		AssetTypeETFs:                 "ETFs",
		AssetTypeStocks:               "Ações Brasil",
		AssetTypeFIIs:                 "FIIs",
		AssetTypeFixedIncome:          "Renda fixa",
		AssetTypeTreasure:             "Tesouro",
		AssetTypeBDRs:                 "BDRs",
		AssetTypeCrypto:               "Cripto",
		KeysByGroup:                   "por grupo",
		StocksColumnTotal:             "Total",
		HoldingsSortOriginal:          "ordem original",
		HoldingsSortClass:             "classe",
		HoldingsSortName:              "nome",
		HoldingsSortTotal:             "total",
		HoldingsSortGain:              "ganho",
		HoldingsSortGainPct:           "% de ganho",
		HoldingsSortedBy:              "por %s",
		KeysByType:                    "por tipo",
		ProfileCurrent:                "atual",
	},
}
