package simulator

import (
	"context"
	"log"
	"math"
	"math/rand"
	"time"

	"fleet-monitor/backend/internal/config"
	"fleet-monitor/backend/internal/models"
	"fleet-monitor/backend/internal/repository"
	"fleet-monitor/backend/internal/service"
)

type vehicleState struct {
	vehicle   models.Vehicle
	angle     float64
	radius    float64
	centerLat float64
	centerLon float64
	speed     float64
}

type Simulator struct {
	cfg          config.Config
	repo         *repository.Repository
	fleetService *service.FleetService
	random       *rand.Rand
}

func New(cfg config.Config, repo *repository.Repository, fleetService *service.FleetService) *Simulator {
	return &Simulator{
		cfg:          cfg,
		repo:         repo,
		fleetService: fleetService,
		random:       rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func DefaultVehicles() []models.Vehicle {
	return []models.Vehicle{
		{DeviceID: "dev-001", DriverName: "Ali Karimov", PlateNumber: "01A123BC"},
		{DeviceID: "dev-002", DriverName: "Sardor Nabiyev", PlateNumber: "01B234CD"},
		{DeviceID: "dev-003", DriverName: "Aziza Rustamova", PlateNumber: "01C345DE"},
		{DeviceID: "dev-004", DriverName: "Bekzod Ergashev", PlateNumber: "01D456EF"},
		{DeviceID: "dev-005", DriverName: "Dilnoza Mirzaeva", PlateNumber: "01E567FG"},
		{DeviceID: "dev-006", DriverName: "Jasur Abdullaev", PlateNumber: "01F678GH"},
		{DeviceID: "dev-007", DriverName: "Malika Tursunova", PlateNumber: "01G789HI"},
		{DeviceID: "dev-008", DriverName: "Akmal Ismailov", PlateNumber: "01H890IJ"},
		{DeviceID: "dev-009", DriverName: "Nodira Akhmedova", PlateNumber: "01I901JK"},
		{DeviceID: "dev-010", DriverName: "Farrukh Ubaydullaev", PlateNumber: "01J012KL"},
		{DeviceID: "dev-011", DriverName: "Shahnoza Yuldasheva", PlateNumber: "01K123LM"},
		{DeviceID: "dev-012", DriverName: "Ulugbek Rahmatov", PlateNumber: "01L234MN"},
		{DeviceID: "dev-013", DriverName: "Madina Khudoyberdieva", PlateNumber: "01M345NO"},
		{DeviceID: "dev-014", DriverName: "Temur Sobirov", PlateNumber: "01N456OP"},
		{DeviceID: "dev-015", DriverName: "Mohira Rakhimova", PlateNumber: "01O567PQ"},
		{DeviceID: "dev-016", DriverName: "Oybek Kadirov", PlateNumber: "01P678QR"},
		{DeviceID: "dev-017", DriverName: "Saida Khasanova", PlateNumber: "01Q789RS"},
		{DeviceID: "dev-018", DriverName: "Sherzod Mamatkulov", PlateNumber: "01R890ST"},
		{DeviceID: "dev-019", DriverName: "Nigora Baratova", PlateNumber: "01S901TU"},
		{DeviceID: "dev-020", DriverName: "Rustam Olimov", PlateNumber: "01T012UV"},
	}
}

func (s *Simulator) Run(ctx context.Context) {
	if !s.cfg.SimulatorEnabled {
		log.Printf("simulator is disabled")
		return
	}

	vehicles, err := s.repo.ListVehicles(ctx)
	if err != nil {
		log.Printf("simulator list vehicles: %v", err)
		return
	}

	states := s.buildStates(vehicles)
	for _, state := range states {
		go s.runVehicleLoop(ctx, state)
	}
	go s.runEventLoop(ctx, states)
}

func (s *Simulator) buildStates(vehicles []models.Vehicle) []*vehicleState {
	states := make([]*vehicleState, 0, len(vehicles))
	for i, vehicle := range vehicles {
		angle := (float64(i) / float64(len(vehicles))) * 2 * math.Pi
		states = append(states, &vehicleState{
			vehicle:   vehicle,
			angle:     angle,
			radius:    0.02 + float64(i%4)*0.005,
			centerLat: s.cfg.SimulatorCityLat + (float64(i%5)-2)*0.01,
			centerLon: s.cfg.SimulatorCityLon + (float64(i/5)-2)*0.01,
			speed:     25 + float64((i%6)*7),
		})
	}
	return states
}

func (s *Simulator) runVehicleLoop(ctx context.Context, state *vehicleState) {
	for {
		now := time.Now().UTC()
		state.angle += 0.08 + s.random.Float64()*0.04
		if state.angle > 2*math.Pi {
			state.angle -= 2 * math.Pi
		}

		lat := state.centerLat + math.Sin(state.angle)*state.radius + (s.random.Float64()-0.5)*0.0015
		lon := state.centerLon + math.Cos(state.angle)*state.radius + (s.random.Float64()-0.5)*0.0015
		speed := math.Max(5, state.speed+(s.random.Float64()-0.5)*12)
		course := math.Mod(state.angle*180/math.Pi+90, 360)

		if err := s.fleetService.SaveGPSPoint(ctx, models.GPSPoint{
			VehicleID:  state.vehicle.ID,
			Latitude:   lat,
			Longitude:  lon,
			SpeedKPH:   speed,
			Course:     course,
			RecordedAt: now,
		}); err != nil {
			log.Printf("simulator save gps: %v", err)
		}

		wait := time.Duration(2+s.random.Intn(4)) * time.Second
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return
		}
	}
}

func (s *Simulator) runEventLoop(ctx context.Context, states []*vehicleState) {
	eventTypes := []models.EventType{
		models.EventDrowsiness,
		models.EventSpeeding,
		models.EventHarshBraking,
		models.EventCollisionWarning,
	}

	for {
		wait := time.Duration(30+s.random.Intn(31)) * time.Second
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return
		}

		state := states[s.random.Intn(len(states))]
		lat := state.centerLat + math.Sin(state.angle)*state.radius
		lon := state.centerLon + math.Cos(state.angle)*state.radius
		severity := randomSeverity(s.random)

		if err := s.fleetService.SaveEvent(ctx, models.Event{
			VehicleID:   state.vehicle.ID,
			DeviceID:    state.vehicle.DeviceID,
			DriverName:  state.vehicle.DriverName,
			PlateNumber: state.vehicle.PlateNumber,
			Type:        eventTypes[s.random.Intn(len(eventTypes))],
			Severity:    severity,
			Latitude:    lat,
			Longitude:   lon,
			StartedAt:   time.Now().UTC(),
		}); err != nil {
			log.Printf("simulator save event: %v", err)
		}
	}
}

func randomSeverity(random *rand.Rand) models.Severity {
	value := random.Float64()
	switch {
	case value < 0.55:
		return models.SeverityLow
	case value < 0.9:
		return models.SeverityMedium
	default:
		return models.SeverityCritical
	}
}
