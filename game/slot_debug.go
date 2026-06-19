package game

func (slot *Slot) GetResultDebug(gameInput *Input, inputRNG []int) (*Output, error) {

	output, err, done := checkInuptError(gameInput)
	if done {
		return output, err
	}

	gameOutput := &Output{
		RTPIndex: gameInput.RTPIndex,
		TotalBet: gameInput.BetAmount * gameInput.BetLevel * Config.GameLine * Config.FeatureBuyInfo[gameInput.FeatureBuyIndex].FeatureBuyLevel,
	}

	triggerFGInfo := checkNGWinResultDebug(gameInput, gameOutput, inputRNG)
	checkFGWinResult(gameInput, gameOutput, triggerFGInfo)

	//風控最終檢查
	if gameInput.RoundMaxWinX != 0 && int64(gameOutput.TotalWin/gameOutput.TotalBet) > gameInput.RoundMaxWinX {
		return slot.GetResult(gameInput)
	}
	if gameInput.AgentMaxPayout != 0 && gameOutput.TotalWin > gameInput.AgentMaxPayout {
		return slot.GetResult(gameInput)
	}

	return gameOutput, nil
}

func checkNGWinResultDebug(gameInput *Input, gameOutput *Output, inputRNG []int) *TriggerFGInfo {

	var cascadingRound = 1
	var useSpinState SpinState
	useSpinState = SpinState(getOption(Config.GameStripOption[gameInput.RTPIndex][ESS_NG_1+SpinState(gameInput.Selection)][0]))

	spinInfo := &SpinInfo{
		SpinState:      useSpinState,
		Round:          1,
		CascadingRound: cascadingRound,
	}

	ngWinResult := singleWinResultDebug(gameInput, gameOutput, spinInfo, inputRNG)
	triggerInfo := &TriggerFGInfo{
		WinType:      ngWinResult.WinType,
		FGTotalRound: ngWinResult.FGTotalRound,
	}

	var winLineCount int
	var screenInput = ngWinResult.ScreenOutput
	var ngLastRNG = ngWinResult.LastRNG
	if ngWinResult.WinType&EWT_FREEGAME != 0 {
		winLineCount = 0
	} else {
		winLineCount = len(ngWinResult.WinLine)
	}
	for winLineCount > 0 {
		cascadingRound++
		spinInfo2 := &SpinInfo{
			SpinState:      useSpinState,
			Round:          1,
			CascadingRound: cascadingRound,
			ScreenInput:    screenInput,
			RNG:            ngLastRNG,
		}
		ngWinResult2 := singleWinResult(gameInput, gameOutput, spinInfo2)
		ngLastRNG = ngWinResult2.LastRNG
		screenInput = ngWinResult2.ScreenOutput
		triggerInfo = &TriggerFGInfo{
			WinType:      ngWinResult2.WinType,
			FGTotalRound: ngWinResult2.FGTotalRound,
		}

		if ngWinResult2.WinType&EWT_FREEGAME != 0 {
			winLineCount = 0
		} else {
			winLineCount = len(ngWinResult2.WinLine)
		}
	}

	return triggerInfo
}
