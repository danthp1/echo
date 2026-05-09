package service

// Export unexported functions for use in service_test package tests.
// This file is compiled only during testing (build tag: _test).

// ComputeBestScoreExported exposes computeBestScore for unit testing from service_test package.
var ComputeBestScoreExported = computeBestScore

// ComputeControversialScoreExported exposes computeControversialScore for unit testing from service_test package.
var ComputeControversialScoreExported = computeControversialScore
