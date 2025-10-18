package consts

const (
	DateFormat  = "02.01.2006"
	DayInterval = 60 // Days
)

const (
	FinamURL   = "https://export.finam.ru/export9.out"
	FinamToken = "0cAFcWeA62-vVF8K1uc9fBzAgSUGoR55pHNz5IulMmVGOSYbLg2ebpQRFSRyaLREGWEpY7uXIH0HoEg5ObBbjj3wVCH95Jmykcc-9u3qwWIEH3_CBJcMepYNT1JzHW4iznYL6RUE-GE4A89C0aruZ9ln6nOJlVl_ZC1S6QTMAfbDbuWO54KGQyTZ_P98tvZNWUHSslEoGCEzl8TtWH4dr2vYnGr6xOXJ1qmrmBZEVNARdKSGjokfh8OJ_qq3vW15aeXMIfiWROJeQA143L_CgGFeMo7XfsOL8awXBZsttBegYPrM0Kz0Xiq7h4BanX6jiXJs3jGbmh7gS39ZX9pjjicFr9G5JI2rMteBvPaqoc0TMSo1YRvr1Y4m49I5YrnJHE3i9JflZmBwiHLB4vi49VZ2Z-8X8rN4EBLOBSTcCcxOepaBGmZ-xsjrxLzl-fOTb0FhwJiJCUabcrhhySQkgsYisFeYTBMYm3eBFzizdzHNdSq61MLRO0UXW69G_T-k1u3UicQSip3vIwCECjx8wDCi79EoUu-lufnvZ5hQW0_iA3twUUedTIMZgyvUU76f5j3MMyDbZXfNfEV5TahQosJW02tc6hdcNyfubQm1xxxzNlN6HglYEJtoT_nI7j7XVrHso-P-uMa_zF6GHO-v40iXniPHE7Ta2cUUDezlhB41mWcLmLJljKK2nLxpwoF2hgShzOCiLfXkF1tYz4OODBmmN9gyDJppAbdDqqrpsiSxwaKgh73e_I02eciOxTC4u-6Nxl5RA03j95"
	BaseParams = "apply=0&p=2&e=.txt&dtf=2&tmf=1&MSOR=0&mstimever=on&sep=1&sep2=1&datf=1&at=1&code=%s&f=%s_200901_250909&cn=%s&market=undefined"
)

const (
	SharesDir           = "./shares"
	TargetFile          = "shares.txt"
	TitleRow            = "<TICKER>,<PER>,<DATE>,<TIME>,<OPEN>,<HIGH>,<LOW>,<CLOSE>,<VOL>\r\n"
	TitleDailyPricesRow = "DATE,TICKER,OPEN,CLOSE,LOW,HIGH,DAILY_VOLUME,LIQUIDITY\r\n"
)

var (
	// FinamEM - параметр непонятного назначения, который влияет на цены в выборке
	FinamEM = map[string]int64{
		"LKOH":  8,
		"SBER":  3,
		"GAZP":  16842,
		"TATN":  825,
		"T":     5428482,
		"NVTK":  17370,
		"YDEX":  5239179,
		"GMKN":  5239179,
		"PLZL":  17123,
		"ROSN":  17273,
		"SBERP": 23,
		"SNGSP": 13,
		"SNGS":  4,
		"VTBR":  19043,
		"IRAO":  20516,
		"MOEX":  152798,
		"CHMF":  16136,
		"PIKK":  18654,
		"NLMK":  17046,
		"MTSS":  15523,
		"TATNP": 826,
		"HEAD":  5287020,
		"RUAL":  414279,
		"AFLT":  29,
		"SVCB":  4684694,
		"ALRS":  81820,
		"PHOR":  81114,
		"MAGN":  16782,
		"RTKM":  7,
		"CBOM":  420694,
		"AFKS":  19715,
		"TRNFP": 1012,
		"BSPB":  20066,
		"VKCO":  2901666,
		"FLOT":  2101210,
		"ENPG":  929597,
		"POSI":  2907747,
		"MDMG":  2152359,
		"RENI":  2819863,
		"MSNG":  6,
		"UGLD":  4638507,
		"UPRO":  18584,
		"ASTR":  4577624,
		"HYDR":  20266,
		"FEES":  20509,
		"MGNT":  17086,
		"X5":    5442339,
	}
	Tickers = []string{
		"LKOH",
		"GAZP",
		"SBER",
		"TATN",
		"T",
		"NVTK",
		"YDEX",
		"GMKN",
		"PLZL",
		"ROSN",
		"SBERP",
		"SNGSP",
		"SNGS",
		"VTBR",
		"IRAO",
		"MOEX",
		"CHMF",
		"PIKK",
		"NLMK",
		"MTSS",
		"TATNP",
		//		"HEAD",
		"RUAL",
		"AFLT",
		"SVCB",
		//"ALRS",
		"PHOR",
		"MAGN",
		"RTKM",
		"CBOM",
		"AFKS",
		"TRNFP",
		"BSPB",
		"VKCO",
		"FLOT",
		"ENPG",
		"POSI",
		"MDMG",
		"RENI",
		"MSNG",
		"UGLD",
		"UPRO",
		"ASTR",
		"HYDR",
		"FEES",
		"MGNT",
		"X5",
	}
)
