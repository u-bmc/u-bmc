// SPDX-License-Identifier: BSD-3-Clause

// Package statemgr provides a production-grade state management service for BMC systems.
// It tracks the state of the BMC itself and any number of hosts that the BMC controls,
// using NATS micro framework for service communication and JetStream for persistence.
//
// The service exposes endpoints for querying and managing state transitions of managed
// components through a hierarchical naming scheme (e.g., statemgr.host.0.state).
package statemgr

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/nats-io/nats.go/micro"
	schemav1alpha1 "github.com/u-bmc/u-bmc/api/gen/schema/v1alpha1"
	"github.com/u-bmc/u-bmc/pkg/log"
	"github.com/u-bmc/u-bmc/pkg/state"
	"github.com/u-bmc/u-bmc/service"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// Compile-time assertion that StateMgr implements service.Service.
var _ service.Service = (*StateMgr)(nil)

// StateMgr manages state machines for BMC components and hosts.
type StateMgr struct {
	config
	stateManager *state.Manager
	js           jetstream.JetStream
	nc           *nats.Conn
	tracer       trace.Tracer
}

// New creates a new StateMgr instance with the provided options.
// The service manages state machines for the BMC and configured host components.
func New(opts ...Option) *StateMgr {
	cfg := &config{
		name: "statemgr",
	}
	for _, opt := range opts {
		opt.apply(cfg)
	}
	return &StateMgr{
		config:       *cfg,
		stateManager: state.NewManager(),
		tracer:       otel.Tracer("statemgr"),
	}
}

// Name returns the service name
func (s *StateMgr) Name() string {
	return s.name
}

// Run starts the state manager service, setting up NATS micro endpoints and JetStream
// for persistent state management. It manages state machines for all configured components.
func (s *StateMgr) Run(ctx context.Context, ipcConn nats.InProcessConnProvider) error {
	ctx, span := s.tracer.Start(ctx, "statemgr.Run")
	defer span.End()

	l := log.GetGlobalLogger()
	span.SetAttributes(attribute.String("service.name", s.name))

	l.InfoContext(ctx, "Starting state manager", "service", s.name)

	nc, err := nats.Connect("", nats.InProcessServer(ipcConn))
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("could not connect to IPC: %w", err)
	}
	defer nc.Drain()
	s.nc = nc

	// Initialize JetStream for state persistence
	s.js, err = jetstream.New(nc)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("could not initialize JetStream: %w", err)
	}

	// Create or get the state stream
	streamName := "STATEMGR_STATES"
	_, err = s.js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:        streamName,
		Description: "State manager component states",
		Subjects:    []string{"statemgr.state.*"},
		Retention:   jetstream.LimitsPolicy,
		MaxAge:      0, // Keep forever
		Storage:     jetstream.FileStorage,
		Replicas:    1,
	})
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("could not setup state stream: %w", err)
	}
	span.SetAttributes(attribute.String("stream.name", streamName))

	// Initialize state machines for BMC and hosts
	// BMC state machine
	bmcConfig := state.StateMachineConfig{
		Name:         "bmc.0",
		InitialState: "off",
		Transitions: []state.Transition{
			{From: "off", Trigger: "power_on", To: "on"},
			{From: "on", Trigger: "power_off", To: "off"},
			{From: "on", Trigger: "reset", To: "on"},
		},
		States: []state.StateConfig{
			{State: "off"},
			{State: "on"},
		},
	}
	bmcSM, err := state.NewStateMachine(bmcConfig)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("could not create BMC state machine: %w", err)
	}
	if err := s.stateManager.AddStateMachine(bmcSM); err != nil {
		span.RecordError(err)
		return fmt.Errorf("could not add BMC state machine: %w", err)
	}

	// Host state machines (stubbed for now)
	for i := 0; i < 4; i++ {
		hostConfig := state.StateMachineConfig{
			Name:         fmt.Sprintf("host.%d", i),
			InitialState: "off",
			Transitions: []state.Transition{
				{From: "off", Trigger: "power_on", To: "on"},
				{From: "on", Trigger: "power_off", To: "off"},
				{From: "on", Trigger: "reset", To: "on"},
			},
			States: []state.StateConfig{
				{State: "off"},
				{State: "on"},
			},
		}
		hostSM, err := state.NewStateMachine(hostConfig)
		if err != nil {
			span.RecordError(err)
			return fmt.Errorf("could not create host %d state machine: %w", i, err)
		}
		if err := s.stateManager.AddStateMachine(hostSM); err != nil {
			span.RecordError(err)
			return fmt.Errorf("could not add host %d state machine: %w", i, err)
		}
	}

	// Create micro service
	srv, err := micro.AddService(nc, micro.Config{
		Name:        s.name,
		Description: "System state manager for BMC and host components",
		Version:     "0.0.1",
	})
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("could not create micro service: %w", err)
	}

	// Add endpoint for getting component state
	if err := srv.AddEndpoint("state.get", micro.HandlerFunc(s.handleGetState)); err != nil {
		span.RecordError(err)
		return fmt.Errorf("could not add get state endpoint: %w", err)
	}

	// Add endpoint for triggering state transitions
	if err := srv.AddEndpoint("state.transition", micro.HandlerFunc(s.handleStateTransition)); err != nil {
		span.RecordError(err)
		return fmt.Errorf("could not add state transition endpoint: %w", err)
	}

	// Add endpoint for listing all component states
	if err := srv.AddEndpoint("state.list", micro.HandlerFunc(s.handleListStates)); err != nil {
		span.RecordError(err)
		return fmt.Errorf("could not add list states endpoint: %w", err)
	}

	// Add component-specific endpoints
	components := []string{"bmc.0", "host.0", "host.1", "host.2", "host.3"}
	for _, componentName := range components {
		subject := fmt.Sprintf("statemgr.%s.state", componentName)
		if err := srv.AddEndpoint(subject, micro.HandlerFunc(s.createComponentHandler(componentName))); err != nil {
			span.RecordError(err)
			return fmt.Errorf("could not add endpoint for component %s: %w", componentName, err)
		}
	}

	l.InfoContext(ctx, "State manager started successfully",
		"service", s.name,
		"components", len(components))

	<-ctx.Done()
	l.InfoContext(ctx, "Stopping state manager", "service", s.name, "reason", ctx.Err())

	return ctx.Err()
}

// handleGetState handles requests to get the current state of a component
func (s *StateMgr) handleGetState(req micro.Request) {
	ctx := otel.GetTextMapPropagator().Extract(context.Background(), propagation.HeaderCarrier(req.Headers()))
	_, span := s.tracer.Start(ctx, "statemgr.handleGetState")
	defer span.End()

	var stateReq schemav1alpha1.StateRequest
	if err := stateReq.UnmarshalVT(req.Data()); err != nil {
		span.RecordError(err)
		s.respondWithError(req, ErrUnmarshallingFailed, "invalid protobuf format")
		return
	}

	span.SetAttributes(attribute.String("component", stateReq.ComponentId))

	sm, err := s.stateManager.GetStateMachine(stateReq.ComponentId)
	if err != nil {
		span.RecordError(err)
		s.respondWithError(req, ErrComponentNotFound, fmt.Sprintf("component %s not found", stateReq.ComponentId))
		return
	}

	currentState := sm.CurrentState()
	triggers := sm.PermittedTriggers()

	response := &schemav1alpha1.StateResponse{
		ComponentId:  stateReq.ComponentId,
		CurrentState: fmt.Sprintf("%v", currentState),
		Success:      true,
		Timestamp:    time.Now().Unix(),
		Triggers:     make([]string, len(triggers)),
	}

	for i, trigger := range triggers {
		response.Triggers[i] = fmt.Sprintf("%v", trigger)
	}

	s.respondWithProtobuf(req, response)
}

// handleStateTransition handles requests to trigger state transitions
func (s *StateMgr) handleStateTransition(req micro.Request) {
	ctx := otel.GetTextMapPropagator().Extract(context.Background(), propagation.HeaderCarrier(req.Headers()))
	_, span := s.tracer.Start(ctx, "statemgr.handleStateTransition")
	defer span.End()

	var stateReq schemav1alpha1.StateRequest
	if err := stateReq.UnmarshalVT(req.Data()); err != nil {
		span.RecordError(err)
		s.respondWithError(req, ErrUnmarshallingFailed, "invalid protobuf format")
		return
	}

	span.SetAttributes(
		attribute.String("component", stateReq.ComponentId),
		attribute.String("trigger", stateReq.Trigger),
	)

	sm, err := s.stateManager.GetStateMachine(stateReq.ComponentId)
	if err != nil {
		span.RecordError(err)
		s.respondWithError(req, ErrComponentNotFound, fmt.Sprintf("component %s not found", stateReq.ComponentId))
		return
	}

	previousState := sm.CurrentState()

	// Fire the state transition
	if err := sm.Fire(ctx, stateReq.Trigger); err != nil {
		span.RecordError(err)
		s.respondWithError(req, ErrInvalidStateTransition, fmt.Sprintf("transition failed: %v", err))
		return
	}

	currentState := sm.CurrentState()

	response := &schemav1alpha1.StateResponse{
		ComponentId:   stateReq.ComponentId,
		CurrentState:  fmt.Sprintf("%v", currentState),
		PreviousState: fmt.Sprintf("%v", previousState),
		Success:       true,
		Timestamp:     time.Now().Unix(),
	}

	// Persist state change to JetStream
	if err := s.persistStateChange(ctx, stateReq.ComponentId, response); err != nil {
		span.RecordError(err)
		s.respondWithError(req, ErrStatePersistenceFailed, err.Error())
		return
	}

	// Send power management request if this is a power-related transition
	if stateReq.Trigger == "power_on" || stateReq.Trigger == "power_off" {
		if err := s.sendPowerRequest(ctx, stateReq.ComponentId, stateReq.Trigger); err != nil {
			span.RecordError(err)
			// Log error but don't fail the state transition
			l := log.GetGlobalLogger()
			l.ErrorContext(ctx, "Failed to send power request", "error", err, "component", stateReq.ComponentId, "trigger", stateReq.Trigger)
		}
	}

	s.respondWithProtobuf(req, response)
}

// handleListStates handles requests to list all component states
func (s *StateMgr) handleListStates(req micro.Request) {
	ctx := otel.GetTextMapPropagator().Extract(context.Background(), propagation.HeaderCarrier(req.Headers()))
	_, span := s.tracer.Start(ctx, "statemgr.handleListStates")
	defer span.End()

	machineNames := s.stateManager.ListStateMachines()
	states := make([]*schemav1alpha1.ComponentStatus, 0, len(machineNames))

	for _, name := range machineNames {
		sm, err := s.stateManager.GetStateMachine(name)
		if err != nil {
			continue // Skip machines that can't be retrieved
		}

		currentState := sm.CurrentState()
		triggers := sm.PermittedTriggers()
		triggerStrings := make([]string, len(triggers))
		for i, trigger := range triggers {
			triggerStrings[i] = fmt.Sprintf("%v", trigger)
		}

		status := &schemav1alpha1.ComponentStatus{
			ComponentId:       name,
			State:             fmt.Sprintf("%v", currentState),
			PermittedTriggers: triggerStrings,
			LastUpdated:       time.Now().Unix(),
		}
		states = append(states, status)
	}

	span.SetAttributes(attribute.Int("components.count", len(states)))
	s.respondWithProtobuf(req, states)
}

// createComponentHandler creates a handler for a specific component
func (s *StateMgr) createComponentHandler(componentName string) micro.HandlerFunc {
	return func(req micro.Request) {
		ctx := otel.GetTextMapPropagator().Extract(context.Background(), propagation.HeaderCarrier(req.Headers()))
		_, span := s.tracer.Start(ctx, "statemgr.componentHandler")
		defer span.End()

		span.SetAttributes(attribute.String("component", componentName))

		// Parse the subject to determine the requested operation
		subject := req.Subject()
		parts := strings.Split(subject, ".")

		if len(parts) < 4 {
			s.respondWithError(req, ErrInvalidRequest, "invalid subject format")
			return
		}

		sm, err := s.stateManager.GetStateMachine(componentName)
		if err != nil {
			span.RecordError(err)
			s.respondWithError(req, ErrComponentNotFound, fmt.Sprintf("component %s not found", componentName))
			return
		}

		currentState := sm.CurrentState()
		triggers := sm.PermittedTriggers()
		triggerStrings := make([]string, len(triggers))
		for i, trigger := range triggers {
			triggerStrings[i] = fmt.Sprintf("%v", trigger)
		}

		response := &schemav1alpha1.StateResponse{
			ComponentId:  componentName,
			CurrentState: fmt.Sprintf("%v", currentState),
			Success:      true,
			Timestamp:    time.Now().Unix(),
			Triggers:     triggerStrings,
		}

		s.respondWithProtobuf(req, response)
	}
}

// persistStateChange persists state changes to JetStream for durability
func (s *StateMgr) persistStateChange(ctx context.Context, component string, state *v1alpha1.StateResponse) error {
	ctx, span := s.tracer.Start(ctx, "statemgr.persistStateChange")
	defer span.End()

	data, err := state.MarshalVT()
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("%w: %v", ErrMarshallingFailed, err)
	}

	subject := fmt.Sprintf("statemgr.state.%s", component)
	_, err = s.js.Publish(ctx, subject, data)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("%w: %v", ErrStatePersistenceFailed, err)
	}

	span.SetAttributes(
		attribute.String("component", component),
		attribute.String("subject", subject),
	)

	return nil
}

// sendPowerRequest sends a power management request to the powermgr service
func (s *StateMgr) sendPowerRequest(ctx context.Context, componentId, trigger string) error {
	ctx, span := s.tracer.Start(ctx, "statemgr.sendPowerRequest")
	defer span.End()

	// Create power request
	powerReq := &schemav1alpha1.StateRequest{
		ComponentId: componentId,
		Trigger:     trigger,
		Timestamp:   time.Now().Unix(),
	}

	data, err := powerReq.MarshalVT()
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("%w: %v", ErrMarshallingFailed, err)
	}

	// Inject tracing headers
	prop := otel.GetTextMapPropagator()
	header := make(propagation.HeaderCarrier)
	prop.Inject(ctx, header)

	// Send request to powermgr
	subject := fmt.Sprintf("powermgr.%s.power", componentId)
	msg := &nats.Msg{
		Subject: subject,
		Header:  nats.Header(header),
		Data:    data,
	}

	response, err := s.nc.RequestMsgWithContext(ctx, msg)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("%w: %v", ErrPowerManagerCommunication, err)
	}

	// Parse response to check if power operation succeeded
	var powerResp schemav1alpha1.StateResponse
	if err := powerResp.UnmarshalVT(response.Data); err != nil {
		span.RecordError(err)
		return fmt.Errorf("%w: %v", ErrUnmarshallingFailed, err)
	}

	if !powerResp.Success {
		return fmt.Errorf("%w: %s", ErrPowerManagerCommunication, powerResp.Error)
	}

	span.SetAttributes(
		attribute.String("component", componentId),
		attribute.String("trigger", trigger),
		attribute.String("subject", subject),
	)

	return nil
}

// respondWithProtobuf sends a protobuf response
func (s *StateMgr) respondWithProtobuf(req micro.Request, data interface{}) {
	var response []byte
	var err error

	switch v := data.(type) {
	case *schemav1alpha1.StateResponse:
		response, err = v.MarshalVT()
	case []*schemav1alpha1.ComponentStatus:
		// For slice responses, we need to create a wrapper message
		// For now, just marshal the first item or return empty
		if len(v) > 0 {
			response, err = v[0].MarshalVT()
		} else {
			response = []byte{}
		}
	default:
		s.respondWithError(req, ErrMarshallingFailed, "unsupported response type")
		return
	}

	if err != nil {
		s.respondWithError(req, ErrMarshallingFailed, err.Error())
		return
	}
	req.Respond(response)
}

// respondWithError sends an error response
func (s *StateMgr) respondWithError(req micro.Request, err error, details string) {
	response := &schemav1alpha1.StateResponse{
		Success:   false,
		Error:     fmt.Sprintf("%v: %s", err, details),
		Timestamp: time.Now().Unix(),
	}

	data, _ := response.MarshalVT()
	req.Respond(data)
}
