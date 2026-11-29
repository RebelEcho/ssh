// Copyright 2026 RebelEcho. Modifications licensed under Apache-2.0.
// See the repository LICENSE and NOTICE for the upstream terms.

//go:build !noupdates

package main

// selfUpdateGate mirrors internal/workbench's updatesDisabled: a plain build
// keeps every update path, a -tags noupdates build compiles them away.
const selfUpdateGate = false
