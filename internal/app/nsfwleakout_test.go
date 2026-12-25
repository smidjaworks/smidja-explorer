package app

// The calls of TestNothingMarkedLeaks that prove nothing on its library,
// and the methods it leaves out, each with the reason.

// sameShown are the calls that answer the same with the marked files shown,
// on this library, by what tests them.
var sameShown = map[string]string{
	"Describe.Asks":                 "nothing is asked for here: TestAnAskNamesNothingHidden",
	"Describe.Plan":                 "no description model here: TestAnAskNamesNothingHidden",
	"Descriptions.SuggestedTags":    "no model read a description here; a hidden file is refused as Descriptions.Of refuses it",
	"Extension.ChooseIn":            "no view is kept here, so it is refused: TestAChooserListsNothingHidden asks its rows",
	"Extension.ChooserList":         "no view is kept here, so it is refused: TestAChooserListsNothingHidden asks its rows",
	"Faces.Overview":                "no face model here: TestHiddenFilesLeaveTheFaces",
	"FileOps.Clipboard":             "a count of what was copied, by the owner's own press",
	"FileOps.Transfers":             "nothing is copied here: TestATransferOfWhatIsHiddenHasNoName",
	"FolderImport.State":            "nothing is imported here: TestAnImportIntoAHiddenFolderHasNoName",
	"Lookalike.FindSimilarFace":     "no face model here: TestHiddenFilesLeaveTheFaces",
	"Lookalike.LookalikeGroupFiles": "a group is asked by its ID; the groups with a hidden file are in LookalikeGroups",
	"Review.NameRead":               "no description model here; it counts the files of Review.GroupFiles",
	"Settings.FolderOverlaps":       "Windows' own folders, which the fake has none of",
	"Suggest.Plan":                  "the files are asked for by the owner; those hidden are dropped as Describe.Plan drops them",
	"Tag.AutoRuns":                  "no rule here: TestARuleCountsNothingHidden",
	"Tag.AutoWould":                 "no image model here: TestARuleCountsNothingHidden",
	"Tag.FacesOf":                   "no face is answered here: TestHiddenFilesLeaveTheFaces",
	"Tag.FindImages":                "no rule and no text model here: TestTagMatchLeavesHiddenFilesOut",
	"Tag.HowSuggested":              "about the tag, no file",
	"Tag.Related":                   "too few files here: libtest's NsfwLeavesEveryCount",
}

// leftOut are the methods the walk does not call, by the reason: they show
// the window no file, folder or count of files, or show them on purpose.
var leftOut = map[string]string{
	"about the app, its data folder, its window or its tray": `
		App.AnswerClose App.CheckLibrary App.ChooseDataFolder App.DataFolder App.FileDragTaken App.HideKeptCopy
		App.LeaveNow App.LibraryHealth App.Licences App.Metrics App.MoveDataFolder App.OpenDataFolder App.OpenKeptCopy App.QueueSeen App.Quit
		App.QuitNow App.SetTray App.SetUnsaved App.ShowLog Settings.BackgroundLimits Settings.ResetBackgroundLimits Settings.SetBackgroundLimits
		Settings.SetStartWithWindows Storage.RemoveBeforeRestore`,
	"the diagnostics the owner copies for a report: totals of the whole library, as the Queue counts them, and no name": `
		App.Diagnostics`,
	"counts the files it is given, which the window picked from what it shows; the count leaves out a hidden part": `
		FileGroup.Count`,
	"writes a setting or the window's own state and answers with none of it": `
		Settings.Change Settings.Set Settings.SaveFolded Settings.SaveGridSpacing Settings.SaveItemOrder Settings.SaveList
		Settings.SaveDescriptionsView Settings.SaveNotInLibraryHidden Settings.SavePanel Settings.SaveRecentColour Settings.SaveSidebarHidden
		Settings.SaveSidebarOrder Settings.SaveSidebarTags Settings.SaveSidebarTagsOut Settings.SaveTabs Settings.SaveTileSize
		Settings.SetExcludePatterns Settings.AddLibraryDir Settings.RemoveLibraryDir Settings.ExcludeDir Settings.IncludeDir
		Settings.ShowIgnoreFile Settings.PickFolder Settings.CleanUpThumbs Settings.ThumbCleanup Settings.VideoSupport`,
	"the copies of library.db, files of the app's own": `
		Settings.LibraryCopies Settings.SetLibraryCopies Settings.CopyLibraryNow Settings.CopyList Settings.RestoreAtNextStart
		Settings.CancelRestore Settings.SetCopiesFolder`,
	"models, their files and their server: no file of the library": `
		Model.CancelSwitch Model.CancelVideoPack Model.CheckForModels Model.CheckMove Model.Download Model.DownloadedLicences Model.LicenceText Model.Models
		Model.MoveFolder Model.Pause Model.Remove Model.Resume Model.Retry Model.RevealFolder Model.Select Model.SetCatalogueAddress Model.VideoPack
		Model.ShowModelFiles Server.CheckServer Server.Server Server.SetServer Server.SetServerKey Server.StartServer
		Server.StartServerAgain Server.StopServer Tag.CompareTaggers Tag.CancelComparison Tag.ComparisonState Tag.ComparisonReport
		Tag.CaptionCalibration Tag.Scoring Tag.AutoRules Tag.SetAutoRule Sequence.Learning Sequence.SetLearning Role.SetRoleRule`,
	"the user guide built into the app: its articles, no file of the library": `
		Guide.Article Guide.Contents Guide.Search`,
	"the app's own updates": `
		Updates.Check Updates.Download Updates.Install Updates.InstallAtQuit Updates.OpenReleasePage Updates.Pause Updates.Resume
		Updates.Seen Updates.SetEvery Updates.Skip Updates.Status Updates.Stop Updates.Unskip`,
	"the assistants' switches and their calls, which hold what an assistant asked and how many files it got; an assistant is given nothing hidden (TestAnAssistantIsGivenNothingHidden)": `
		Assistant.Calls Assistant.Connect Assistant.CopyText Assistant.DismissRefused Assistant.RevealCalls Assistant.SetAccess
		Assistant.SetTool Assistant.State Privacy.AddNeverSendFolder Privacy.AddNeverSendTag Privacy.RemoveNeverSendFolder
		Privacy.RemoveNeverSendTag Privacy.SentSummary`,
	"extensions: what one is given and shows goes through the assistants' scope (extensionplace.go)": `
		Extension.Act Extension.AddAddress Extension.AddFile Extension.AddFolder Extension.Agree Extension.AskAgain Extension.Bridge Extension.Calls
		Extension.CancelCommand Extension.CanvasCall Extension.CanvasGrew Extension.CanvasOpens Extension.ChooseAddFile Extension.ChooseAddFolder Extension.CloseDialog
		Extension.Commands Extension.Dialog Extension.DismissNotice Extension.Forget Extension.ForgetFound Extension.Formats Extension.GoBack
		Extension.Grant Extension.List Extension.PendingUpdate Extension.Reach Extension.Remove Extension.ReviewFile Extension.ReviewNow
		Extension.RunCommand Extension.Scope Extension.SetBackground Extension.SetMinLevel Extension.ShowPlace Extension.Switch
		Extension.SwitchAll Extension.Test Extension.Update`,
	"the marketplace: extensions to add, no file": `
		ExtensionMarket.AddSource ExtensionMarket.Browse ExtensionMarket.Cancel ExtensionMarket.CheckSource ExtensionMarket.Install
		ExtensionMarket.Item ExtensionMarket.Readme ExtensionMarket.Refresh ExtensionMarket.RemoveSource ExtensionMarket.RenameSource
		ExtensionMarket.Review ExtensionMarket.SetDailyCheck ExtensionMarket.State ExtensionMarket.SwitchMarket
		ExtensionMarket.SwitchSource ExtensionMarket.TakeOver ExtensionMarket.Updates`,
	"an export holds everything, on purpose: a copy that leaves files out in silence is a fault (board 233)": `
		Export.Exchange Export.Export Export.ExportPlan Export.Import Export.LastExport Export.PendingImport Export.PickExport
		Export.ReadHeader Export.RevealExport Export.StopExchange Metadata.Write`,
	"the files an import did not find: no row of the library; those the export marks are left out (TestFilesNotFoundOfAnImportLeaveTheMarkedOut in feature/exchanges)": `
		Export.Unmatched Export.SaveUnmatched Export.LookAgain`,
	"background work as a whole: it goes on with every file and is counted without a name (board 233)": `
		Job.Activity Job.Background Job.Describe Job.GPU Job.Pause Job.PauseFor Job.RestartWorker Job.Resume Job.ResumeNow
		Job.RetryFailed Job.RetryFiles Job.RetrySetAside Job.RunNow Job.RunNowPastHolds Job.RunningPrograms Job.SetAside
		Job.SetAsideCount Job.Status Job.TryAgain Work.Retry Work.TryAgain Work.Watch Describe.Library Describe.SetLibrary
		Describe.Cancel Library.SearchIndex Library.Rescan Palette.Coverage Suggest.PlanLibrary Suggest.SetLibrary Suggest.Status
		Faces.Found Faces.Matching`,
	"asks for work on files the window picked, or on a tag's best matches, which Suggest.Plan's reading leaves the hidden out of": `
		Describe.Ask Describe.Now Suggest.PlanForTag Suggest.Run Suggest.RunForTag`,
	"the history and the file log keep their lines, the names of what is hidden left out (feature/undo: TestTheLogNamesNothingHidden, TestTheHistoryNamesNothingHidden)": `
		Undo.History Undo.Redo Undo.Undo Undo.UndoTo FileLog.Entries FileLog.FileOf FileLog.Info FileLog.Reveal FileLog.RevealEntry
		FileLog.Summary`,
	"writes on files and folders the window picked; its answer says what it did to them": `
		Collection.Add Collection.Create Collection.Delete Collection.Move Collection.Remove Collection.Rename Collection.Reorder
		Collection.ToggleFavourites Descriptions.Edit Descriptions.GroupsLooser Descriptions.GroupsTighter Descriptions.Remove Faces.Answer Faces.Apart Faces.Hide Faces.Name Faces.NotFace
		Faces.Show Faces.TakeBack FileOps.AnswerClash FileOps.CancelTransfer FileOps.ClipFiles FileOps.Copy FileOps.CopyUp
		FileGroup.Make FileGroup.Ungroup FileOps.Move FileOps.NewFolder FileOps.PasteFiles FileOps.Rename FileOps.RenameDir FileOps.RetryTransfer
		FileOps.StopCopyUpPlan Library.CopyPaths Library.Delete Library.KeepAllDuplicates Library.KeepCopies Library.KeepCopy
		Library.KeepOnlyCopies Library.KeepSuggestedInExact Library.NotADuplicate Library.NotDuplicates Library.OpenExternal
		Library.RemoveDuplicates Library.RemoveMissing Library.ResolveIdentityChoice Library.Reveal Library.SetNote Library.SetTurn
		Library.SetVisible Library.UnkeepCopy Lookalike.LookalikesLooser Lookalike.LookalikesTighter Lookalike.NotAlike
		Lookalike.TakeOutOfGroup Nav.Reveal Nav.SetOrder Nav.SetShows Nav.StopWalk Nav.Walk Nsfw.SetDirs Nsfw.ToggleFiles
		Pin.LookAgain Pin.Move Pin.PinDir Pin.PinFile Pin.PointAt Pin.Rename Pin.SetIcon Pin.Unpin Review.Confirm Review.ConfirmFile
		Review.CreateTags Review.MapName Review.MapToNewTag Review.NotATag Review.Pick Review.Recheck Review.Reject
		Review.StopIgnoring Sequence.Add Sequence.Confirm Sequence.LookHere Sequence.Make Sequence.Move Sequence.NotSequence
		Sequence.NotStep Sequence.Rename Sequence.SetRole Source.OpenURL Source.SetBatchLabel Tag.Add Tag.AddAlias Tag.AddMany
		Tag.AddNew Tag.ChangeKindAndMerge Tag.ClearFace Tag.Create Tag.Delete Tag.DeleteEmpty Tag.DrawFace Tag.IsFace Tag.KeepAlias
		Tag.Merge Tag.MergeMany Tag.NotDuplicates Tag.NotFace Tag.RemoveAlias Tag.RemoveFace Tag.Rename Tag.RenameKeeping
		Tag.SetByFace Tag.SetDescription Tag.SetFace Tag.SetKind Tag.SetLinks Tag.SetMedia Tag.SetMedium Tag.SetSeries Tag.SplitAlias
		Tag.TakeOff View.Delete View.Move View.Save View.Update`,
	"the paths of the window's own tabs, each climbed to a folder that shows: TestAHiddenFolderIsRefused": `
		Nsfw.ShownAbove`,
	"names of tags and of sources alone": `
		Review.Sources
		Tag.AliasesToCheck Tag.Duplicates Descriptions.LikeTags Review.Ignored Review.Seq`,
	"faces: TestHiddenFilesLeaveTheFaces": `
		Faces.Faces Faces.SetOf Tag.FacesUsed Library.PersonMatches`,
	"takes a run of a rule back and answers with nothing": `
		Tag.TakeBackAutoRun`,
	"the tag match's answered files: TestTagMatchLeavesHiddenFilesOut": `
		Tag.AnsweredFiles`,
	"a tag's picture being cut; one cut from a hidden file is neither listed nor served, and no hidden file is held (TestATagsPictureOfAHiddenFileIsNotShown)": `
		Tag.ChoosePicture Tag.ClearPicture Tag.HoldPictureOf Tag.SetPicture`,
	"a picture from outside the library; one that is a hidden file of it is said to be outside (feature/outside)": `
		Outside.ChooseImage Outside.FindSimilarOutside Outside.ForgetOutside Outside.OutsideReady Outside.PasteImage
		Outside.ReadOutside Outside.SaveOutside`,
	"an import from a folder: TestAnImportIntoAHiddenFolderHasNoName": `
		FolderImport.Levels FolderImport.Plan FolderImport.Result FolderImport.SaveSkipped FolderImport.Start FolderImport.Stop
		FolderImport.TagSkipped`,
}
