//go:build wasm
// +build wasm

// The sim for the site (web/), which runs it in a worker. Requests and results are protojson
// strings: the worker sends JSON and reads JSON, so the site needs no protobuf library.
package main

import (
	"log"
	"runtime/debug"
	"syscall/js"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	proto "github.com/wowsims/wotlk/sim/core/proto"
	protojson "google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

func init() {
	sim.RegisterAll()
	// The CoAC classes read Masterwork's data, which the browser has no other way to reach.
	webdata.Load()
}

var marshal = protojson.MarshalOptions{EmitUnpopulated: true}

func main() {
	js.Global().Set("computeStatsJson", js.FuncOf(computeStatsJson))
	js.Global().Set("raidSimAsyncJson", js.FuncOf(raidSimAsyncJson))
	js.Global().Set("statWeightsAsyncJson", js.FuncOf(statWeightsAsyncJson))
	js.Global().Set("coacWeightsAsyncJson", js.FuncOf(coacWeightsAsyncJson))
	js.Global().Call("wasmready")
	<-make(chan struct{})
}

// computeStatsJson takes a ComputeStatsRequest and returns a ComputeStatsResult.
func computeStatsJson(this js.Value, args []js.Value) (response interface{}) {
	defer func() {
		if err := recover(); err != nil {
			response = toJson(&proto.ComputeStatsResult{ErrorResult: panicText(err)})
		}
	}()
	csr := &proto.ComputeStatsRequest{}
	if err := protojson.Unmarshal([]byte(args[0].String()), csr); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	return toJson(core.ComputeStats(csr))
}

// raidSimAsyncJson takes a RaidSimRequest and sends each ProgressMetrics to args[1] as it comes.
// It returns the last one, which holds finalRaidResult.
func raidSimAsyncJson(this js.Value, args []js.Value) interface{} {
	rsr := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal([]byte(args[0].String()), rsr); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	reporter := make(chan *proto.ProgressMetrics, 100)
	go core.RunRaidSimAsync(rsr, reporter)
	return relay(args[1], reporter)
}

// statWeightsAsyncJson takes a StatWeightsRequest and sends each ProgressMetrics to args[1] as it
// comes. It returns the last one, which holds finalWeightResult.
func statWeightsAsyncJson(this js.Value, args []js.Value) interface{} {
	swr := &proto.StatWeightsRequest{}
	if err := protojson.Unmarshal([]byte(args[0].String()), swr); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	reporter := make(chan *proto.ProgressMetrics, 100)
	core.StatWeightsAsync(swr, reporter)
	return relay(args[1], reporter)
}

// coacWeightsAsyncJson takes a CoacWeightsRequest and sends each ProgressMetrics to args[1] as it
// comes. It returns the last one, which holds finalCoacWeights.
func coacWeightsAsyncJson(this js.Value, args []js.Value) interface{} {
	req := &proto.CoacWeightsRequest{}
	if err := protojson.Unmarshal([]byte(args[0].String()), req); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	reporter := make(chan *proto.ProgressMetrics, 100)
	go coac.Weights(req, reporter)
	return relay(args[1], reporter)
}

// relay sends the progress to the callback until a final result comes, and returns that.
func relay(callback js.Value, reporter chan *proto.ProgressMetrics) js.Value {
	for progress := range reporter {
		out := toJson(progress)
		callback.Invoke(out)
		if progress.FinalRaidResult != nil || progress.FinalWeightResult != nil || progress.FinalCoacWeights != nil {
			return out
		}
	}
	return js.Undefined()
}

func toJson(m googleProto.Message) js.Value {
	output, err := marshal.Marshal(m)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		return js.Undefined()
	}
	return js.ValueOf(string(output))
}

func panicText(err interface{}) string {
	text := ""
	switch e := err.(type) {
	case string:
		text = e
	case error:
		text = e.Error()
	}
	return text + "\nStack Trace:\n" + string(debug.Stack())
}
