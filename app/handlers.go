package main

import (
    "net/http"

    "github.com/labstack/echo/v4"
)


func createDeviceHandler(s *Store) echo.HandlerFunc {
    return func(c echo.Context) error {
        var payload CreateDevicePayload

        if err := c.Bind(&payload); err != nil {
            return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid json"})
        }

        if payload.Hostname == "" || payload.DeviceType == "" || payload.OSType == "" || payload.Owner.FirstName == "" || payload.Owner.LastName == "" {
            return c.JSON(http.StatusBadRequest, map[string]string{"error": "missing required fields"})
        }

        d, err := s.CreateDevice(payload)
        if err != nil {
            if err == ErrInvalidDeviceType || err == ErrInvalidOSType {
                return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
            }

            return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create device"})
        }

        return c.JSON(http.StatusCreated, d)
    }
}


func listDevicesHandler(s *Store) echo.HandlerFunc {
    return func(c echo.Context) error {
        list, err := s.ListDevices()
        if err != nil {
            return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch devices"})
        }

        return c.JSON(http.StatusOK, list)
    }
}

func listDeviceByIdHandler(s *Store) echo.HandlerFunc {
    return func(c echo.Context) error {
        id := c.Param("id")

        device, err := s.ListDeviceById(id)
        if err != nil {
            return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch device with id " + id})
        }

        return c.JSON(http.StatusOK, device)
    }
}