// Package libtest is the set of tests every contracts.Library must pass. The
// in-memory library and the SQLite one both run it, so a test written
// against the fake holds for the real store.
//
// changes.go is the table of every write of the library and the areas it
// marks (ADR 0051): a new write method gets a row there. A write of no area
// is also called in quietwrites.go, which checks it moves no count, or
// listed there in notRun with what it writes.
package libtest

import (
	"context"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/suite"
)

// Store is a Library with the two extras the tests need.
type Store interface {
	c.Library
	// SetClock replaces the clock the store stamps rows with.
	SetClock(now func() time.Time)
	// Jobs returns every job, by ID.
	Jobs(ctx context.Context) ([]c.Job, error)
}

// Run runs every test, each against a new, empty store from open.
func Run(t *testing.T, open func(t *testing.T) Store) {
	tests := map[string]func(*testing.T, Store){
		"DirsAndLibraryFlag":                           testDirsAndLibraryFlag,
		"LibraryDirsAreTheMarkedFoldersOnly":           testLibraryDirsAreTheMarkedFoldersOnly,
		"MarkDirsMissingTakesEverythingBelow":          testMarkDirsMissingTakesEverythingBelow,
		"ShareRootIsOneFolder":                         testShareRootIsOneFolder,
		"RescanKeepsProbeUnlessTheFileChanged":         testRescanKeepsProbeUnlessTheFileChanged,
		"Query":                                        testQuery,
		"FileCountsAreDirect":                          testFileCountsAreDirect,
		"ExtSpaceSumsTheLibraryFolder":                 testExtSpaceSumsTheLibraryFolder,
		"TableSpaceIsLargestFirst":                     testTableSpaceIsLargestFirst,
		"FileNamesAreTheFolderOnDisk":                  testFileNamesAreTheFolderOnDisk,
		"ScanStateIsWhatWasListed":                     testScanStateIsWhatWasListed,
		"DeletedFilesAreHiddenUntilFoundAgain":         testDeletedFilesAreHiddenUntilFoundAgain,
		"MissingFilesAreRemovedByHand":                 testMissingFilesAreRemovedByHand,
		"ExistingFilesAreTheRowsThatAreLeft":           testExistingFilesAreTheRowsThatAreLeft,
		"ExcludedFolderLeavesTheLibrary":               testExcludedFolderLeavesTheLibrary,
		"HiddenFilesAreLeftOutUnlessShown":             testHiddenFilesAreLeftOutUnlessShown,
		"AppFilesAreLeftOutUnlessAsked":                testAppFilesAreLeftOutUnlessAsked,
		"WrittenFilesAreKnownByWhatTheyDescribe":       testWrittenFilesAreKnownByWhatTheyDescribe,
		"WhatAFileHeldIsKeptWithItsStep":               testWhatAFileHeldIsKeptWithItsStep,
		"WrittenFilesFollowAMove":                      testWrittenFilesFollowAMove,
		"HiddenFolderIsLeftOutUnlessShown":             testHiddenFolderIsLeftOutUnlessShown,
		"SettingsAreKeptByKey":                         testSettingsAreKeptByKey,
		"SuggestionsNeverTouchTheOwnersDecisions":      testSuggestionsNeverTouchTheOwnersDecisions,
		"TakingATagOff":                                testTakingATagOff,
		"CountingTags":                                 testCountingTags,
		"CountingAnswers":                              testCountingAnswers,
		"AnswersByProducer":                            testAnswersByProducer,
		"CountingTagUses":                              testCountingTagUses,
		"OnlyKeepsTheFilesNamed":                       testOnlyKeepsTheFilesNamed,
		"CountingTagsLeavesFilesOut":                   testCountingTagsLeavesFilesOut,
		"FilteringOnSuggestedTags":                     testFilteringOnSuggestedTags,
		"SearchingAPersonByFace":                       testSearchingAPersonByFace,
		"TagDescriptionAndTagsOf":                      testTagDescriptionAndTagsOf,
		"TagLinksKeepTheOwnersOrder":                   testTagLinksKeepTheOwnersOrder,
		"TagLinksFollowAMergeAndADelete":               testTagLinksFollowAMergeAndADelete,
		"TagMediaAndTheFileKind":                       testTagMediaAndTheFileKind,
		"RenamingOntoATakenName":                       testRenamingOntoATakenName,
		"AliasesAreAddedAndRemoved":                    testAliasesAreAddedAndRemoved,
		"DeletingATag":                                 testDeletingATag,
		"DeletingTheEmptyTags":                         testDeletingTheEmptyTags,
		"MergingTags":                                  testMergingTags,
		"MergingKeepsTheDescriptionAndMovesCharacters": testMergingKeepsTheDescriptionAndMovesCharacters,
		"EvidenceIsReplacedByIdentity":                 testEvidenceIsReplacedByIdentity,
		"PruneKeepsWhatCannotBeMadeAgain":              testPruneKeepsWhatCannotBeMadeAgain,
		"PruneGoesInPartsAndStops":                     testPruneGoesInPartsAndStops,
		"OnlyAVisitKeepsAFolder":                       testOnlyAVisitKeepsAFolder,
		"VisitingBelow":                                testVisitingBelow,
		"DirByPathChangesNothing":                      testDirByPathChangesNothing,
		"HasChildrenShownOnly":                         testHasChildrenShownOnly,
		"PruneSparesLibraryAndOpenFolders":             testPruneSparesLibraryAndOpenFolders,
		"Sources":                                      testSources,
		"SentLog":                                      testSentLog,
		"SentManySummaryAndPrune":                      testSentManySummaryAndPrune,
		"QueryNotUnder":                                testQueryNotUnder,
		"TakeOrder":                                    testTakeOrder,
		"ReleaseAndCount":                              testReleaseAndCount,
		"EnsureManyAtOnce":                             testEnsureManyAtOnce,
		"QueryUnprobed":                                testQueryUnprobed,
		"QueryByKeys":                                  testQueryByKeys,
		"QueryBySize":                                  testQueryBySize,
		"QueryByPixels":                                testQueryByPixels,
		"QueryDatedGivesTheFirstKeysDate":              testQueryDated,
		"DirOrder":                                     testDirOrder,
		"DirShows":                                     testDirShows,
		"DirsModified":                                 testDirsModified,
		"RetryWaitsAndGivesUp":                         testRetryWaitsAndGivesUp,
		"PostponeWaitsAndNeverGivesUp":                 testPostponeWaitsAndNeverGivesUp,
		"FailedJobsAreListedAndRetried":                testFailedJobs,
		"FailedJobsSetAside":                           testSetAsideFailed,
		"RetryFailedByExtension":                       testRetryFailedByExtension,
		"SetVideoProbeKeepsTheHash":                    testSetVideoProbeKeepsTheHash,
		"SetDurationOfAFileThatWasRead":                testSetDurationOfAFileThatWasRead,
		"ProbedByExtensionPagesInOrderOfID":            testProbedByExtensionPagesInOrderOfID,
		"SetKindByExtension":                           testSetKindByExtension,
		"DropDescribedByExtension":                     testDropDescribedByExtension,
		"StandInIsKeptWithTheProbe":                    testStandInIsKeptWithTheProbe,
		"RenameFileKeepsTheRow":                        testRenameFileKeepsTheRow,
		"RenameFileOntoATakenName":                     testRenameFileOntoATakenName,
		"RenameDirMovesThePathsBelow":                  testRenameDirMovesThePathsBelow,
		"RenameDirOntoATakenPath":                      testRenameDirOntoATakenPath,
		"SetFileAsideMakesANewRow":                     testSetFileAsideMakesANewRow,
		"MoveFileToAnotherFolder":                      testMoveFileToAnotherFolder,
		"MoveDirIntoAnother":                           testMoveDirIntoAnother,
		"MoveDirLeavesARowSetAside":                    testMoveDirLeavesARowSetAside,
		"MoveFileSetAsideLeavesTheNameToTheOther":      testMoveFileSetAsideLeavesTheNameToTheOther,
		"PruneKeepsAnOwnDescription":                   testPruneKeepsAnOwnDescription,
		"PruneKeepsAnAnswerAboutAFace":                 testPruneKeepsAnAnswerAboutAFace,
		"PruneKeepsTheOwnersOtherAnswers":              testPruneKeepsTheOwnersOtherAnswers,
		"PruneDropsWhatWasOnlySuggested":               testPruneDropsWhatWasOnlySuggested,
		"CrashWithSeveralInFlight":                     testCrashWithSeveralInFlight,
		"CrashAloneCountsAndFails":                     testCrashAloneCountsAndFails,
		"ResetRunning":                                 testResetRunning,
		"TurnIsKeptPerFile":                            testTurnIsKeptPerFile,
		"PruneKeepsATurnedFile":                        testPruneKeepsATurnedFile,
		"WordsMatchNamesInAnyCase":                     testWordsMatchNamesInAnyCase,
		"EvidenceIsAllOrNothing":                       testEvidenceIsAllOrNothing,
		"BatchCountsEachFileOnce":                      testBatchCountsEachFileOnce,
		"FailedJobsWithLimitZero":                      testFailedJobsWithLimitZero,
		"PruneKeepsSourcesAndTheOwnersTags":            testPruneKeepsSourcesAndTheOwnersTags,
		"SourceWithAGivenID":                           testSourceWithAGivenID,
		"EnsureDirsIsEnsureDirForEach":                 testEnsureDirsIsEnsureDirForEach,
		"PinsKeepTheOwnersOrder":                       testPinsKeepTheOwnersOrder,
		"PinFollowsItsTarget":                          testPinFollowsItsTarget,
		"PinOutlivesItsRow":                            testPinOutlivesItsRow,
		"PruneKeepsPinnedFolders":                      testPruneKeepsPinnedFolders,
		"ClaimNewFindsTheMissingTwins":                 testClaimNewFindsTheMissingTwins,
		"AttachFileKeepsEverything":                    testAttachFileKeepsEverything,
		"IdentityChoicesAreListedAndResolved":          testIdentityChoicesAreListedAndResolved,
		"MissingAtIsOneTimePerMarking":                 testMissingAtIsOneTimePerMarking,
	}
	suite.Run(t, open, tests, sourceTests, duplicateTests, foldingTests, foundUndoTests, mergeTests, tagman3Tests, tagIdentityTests, searchTests, mediaTests, collectionTests, undoTests, exchangeTests, modelTests, classifierTests, autoTagTests, changeTests, paletteTests, limitTests, descriptionTests, sequenceTests, sequenceLabelTests, tagFaceTests, tagPictureTests, faceApartTests, faceHiddenTests, faceMarkTests, countQueryTests, extensionTests, nsfwTests, groupTests)
}
