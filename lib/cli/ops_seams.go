package cli

import (
	"github.com/synuns/flint/lib/ops"
)

type (
	doctorCheck  = ops.DoctorCheck
	statusOutput = ops.StatusOutput
)

var (
	runDoctor          = ops.RunDoctor
	runTuning          = ops.RunTuning
	applyHookFix       = ops.ApplyHookFix
	doctorFixReport    = ops.DoctorFixReport
	checkBackupAge     = ops.CheckBackupAge
	checkConflicts     = ops.CheckConflicts
	checkZeroNear      = ops.CheckZeroNear
	checkPendingAge    = ops.CheckPendingAge
	isFlintContainer   = ops.IsFlintContainer
	relTime            = ops.RelTime
	statusWindowedRead = ops.StatusWindowedRead
	tuningKeyMap       = ops.TuningKeyMap
	tuningKeyAll       = ops.TuningKeyAll
	tuningMetaKeys     = ops.TuningMetaKeys
	harnessRegistry    = ops.HarnessRegistry
	DoctorChecks       = ops.DoctorChecks

	composePsFn    = ops.ComposePsFn
	flintBinPathFn = ops.FlintBinPathFn
)

const doctorConflictLimit = ops.DoctorConflictLimit

type (
	MaintStore           = ops.MaintStore
	ConflictStore        = ops.ConflictStore
	SessionStartRecorder = ops.SessionStartRecorder
)

const (
	suspectsDefaultLimit = ops.SuspectsDefaultLimit
	markerKindRecall     = ops.MarkerKindRecall
	nudgePendingLine     = ops.NudgePendingLine
	nudgeReadHint        = ops.NudgeReadHint
	nudgeRecallStartLine = ops.NudgeRecallStartLine
	nudgeReasonRecall    = ops.NudgeReasonRecall
)

var (
	runMaintain           = ops.RunMaintain
	dupSuspectsJSON       = ops.DupSuspectsJSON
	conflictDice          = ops.ConflictDice
	classifyConflict      = ops.ClassifyConflict
	isConflictGroup       = ops.IsConflictGroup
	conflictSummaryPrefix = ops.ConflictSummaryPrefix
	conflictDupThreshold  = ops.ConflictDupThreshold
	maintainRetryDelays   = ops.MaintainRetryDelays
	anyToTime             = ops.AnyToTime
	knownMetaKey          = ops.KnownMetaKey

	RecordHotLen          = ops.RecordHotLen
	HotStats              = ops.HotStats
	LoadHotStats          = ops.LoadHotStats
	PersistHotStats       = ops.PersistHotStats
	readZeroPct           = ops.ReadZeroPct
	metaKV                = ops.MetaKV
	loadHotStatsFromMeta  = ops.LoadHotStatsFromMeta
	loadReadStatsFromMeta = ops.LoadReadStatsFromMeta
	persistHotStatsToMeta = ops.PersistHotStatsToMeta

	configDir         = ops.ConfigDir
	dataFile          = ops.DataFile
	MarkerFile        = ops.MarkerFile
	RecallMarkerFile  = ops.RecallMarkerFile
	WriteMarker       = ops.WriteMarker
	WriteTypedMarker  = ops.WriteTypedMarker
	ReadMarker        = ops.ReadMarker
	ClearMarker       = ops.ClearMarker
	WriteSessionLabel = ops.WriteSessionLabel

	runNudge        = ops.RunNudge
	runSessionStart = ops.RunSessionStart
	runSessionEnd   = ops.RunSessionEnd
	sessionLabel    = ops.SessionLabel

	exposureProfileFn = ExposureProfile
)

type (
	reportDay       = ops.ReportDay
	DailyRow        = ops.ReportDay
	reportOutput    = ops.ReportOutput
	effectOutput    = ops.EffectOutput
	trendOutput     = ops.TrendOutput
	trendPoint      = ops.TrendPoint
	readEventRow    = ops.ReadEventRow
	writeRow        = ops.WriteRow
	htmlDashboard   = ops.HtmlDashboard
	trendRow        = ops.TrendRow
	barSeg          = ops.BarSeg
	ReleaseVerifier = ops.ReleaseVerifier
)

var (
	runReport       = ops.RunReport
	collectEffect   = ops.CollectEffect
	profileHint     = ops.ProfileHint
	readCounters    = ops.ReadCounters
	pctOf           = ops.PctOf
	dupPct          = ops.DupPct
	fallbackPct     = ops.FallbackPct
	trendWindow     = ops.TrendWindow
	chainPct        = ops.ChainPct
	timeWindowHit   = ops.TimeWindowHit
	cellToTime      = ops.CellToTime
	renderDashboard = ops.RenderDashboard
	chipFor         = ops.ChipFor
	EstTok          = ops.EstTok

	runBackup        = ops.RunBackup
	runRestore       = ops.RunRestore
	outInsideGitRepo = ops.OutInsideGitRepo
	BackupKeyPath    = ops.BackupKeyPath
	backupEncryptOn  = ops.BackupEncryptOn
	quoteJSON        = ops.QuoteJSON

	dumpFn    = ops.DumpFn
	restoreFn = ops.RestoreFn
	rotateFn  = ops.RotateFn
	keepFn    = ops.KeepFn

	ErrSignatureInvalid = ops.ErrSignatureInvalid

	syncRules      = ops.SyncRules
	skillSrcDir    = ops.SkillSrcDir
	checkSkillFile = ops.CheckSkillFile
	runUpdateRules = ops.RunUpdateRules
)
