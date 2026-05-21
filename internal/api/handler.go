package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/talhag3/infrabroker/internal/domain"
)

type ProvisionRequest struct {
	ServiceID string                 `json:"service_id"`
	PlanID    string                 `json:"plan_id"`
	Spec      map[string]interface{} `json:"spec"`
}

func ProvisionResource(repo domain.ResourceRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		instanceID := c.Params("instance_id")
		if instanceID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing instance_id"})
		}

		var req ProvisionRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
		}

		// For Phase 1, we directly save as 'active' synchronously
		res := &domain.Resource{
			InstanceID:    instanceID,
			ServiceID:     req.ServiceID,
			PlanID:        req.PlanID,
			Spec:          req.Spec,
			Status:        "active", // Phase 1 synchronous mock
			LastOperation: "provisioned_synchronously",
		}

		if err := repo.Create(c.Context(), res); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"instance_id": instanceID,
			"status":      "active",
		})
	}
}

func GetLastOperation(repo domain.ResourceRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		instanceID := c.Params("instance_id")

		res, err := repo.GetByInstanceID(c.Context(), instanceID)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
		}

		return c.JSON(fiber.Map{
			"state":       res.Status,
			"description": res.LastOperation,
		})
	}
}
