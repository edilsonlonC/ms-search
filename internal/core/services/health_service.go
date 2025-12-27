package services

type HealthCheckService struct {
}

func (hc *HealthCheckService) Check() map[string]string {
	return map[string]string{"status": "ok"}
}
