package integration

import (
	"testing"
	"time"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
	"satlink-command-center/internal/service"
)

func TestTelemetryJobSearchTotalUsesAllFilters(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	ground_station_operator := insertGroundStationOperator(t, ctx, pool, "satellite_operator")
	svc := service.New(repository.NewPostgres(pool))
	mission, task := createWorkflow(t, ctx, svc, ground_station_operator)
	if _, err := repository.NewPostgres(pool).CreateTelemetryJob(ctx, repository.TelemetryJobInput{MissionID: mission.Mission.ID, SatelliteID: mission.SatelliteIDs[0], TaskCode: "UNRELATED-CODE", ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	page, err := repository.NewPostgres(pool).SearchTelemetryJobs(ctx, domain.SearchRequest{Filter: domain.TelemetryJobFilter{Search: task.TaskCode}, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Total != 1 {
		t.Fatalf("items=%d total=%d", len(page.Items), page.Total)
	}
}
