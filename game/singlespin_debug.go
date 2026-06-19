package game

func singleWinResultDebug(gameInput *Input, gameOutput *Output, spinInfo *SpinInfo, inputRNG []int) *WinResult {

	calculator := getCalcDataDebug(gameInput, spinInfo, inputRNG)
	winResult := &WinResult{}
	resetScreenClear(winResult, calculator)
	calculator.calcWayWin(winResult)
	calculator.calcWinRecord(winResult)
	calculator.checkScreenOutput(winResult)
	if len(winResult.WinLine) == 0 {
		calculator.calcFGWin(winResult)
	}
	calculator.calcFGTriggerInfo(winResult, spinInfo)
	//填入其他資訊
	winResult.Screen = spinInfo.Screen
	winResult.SpinState = calculator.SpinState
	winResult.CascadingRound = spinInfo.CascadingRound
	winResult.ScreenMultiplier = calculator.ScreenMulti
	winResult.TotalScore = winResult.TotalScoreOrg * calculator.ScreenMulti
	winResult.RNG = calculator.RNG

	gameOutput.WinResult = append(gameOutput.WinResult, winResult)
	gameOutput.TotalWin += winResult.TotalScore

	return winResult
}
