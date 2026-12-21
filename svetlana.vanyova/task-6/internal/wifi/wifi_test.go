package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	service "github.com/KarKar07/task-6/internal/wifi"
)

//go:generate go run github.com/vektra/mockery/v2@v2.53.3 --name WiFiHandle --testonly --outpkg wifi_test --output . --filename WiFiHandle_test.go --structname MockWiFiHandle

func TestNew(t *testing.T) {
	handle := NewMockWiFiHandle(t)

	require.Same(t, handle, service.New(handle).WiFi)
}

func TestGetNamesSuccess(t *testing.T) {
	handle := NewMockWiFiHandle(t)

	interfaces := []*wifi.Interface{
		{Name: "wlp2s0"},
		{Name: "wlp3s0"},
	}

	handle.On("Interfaces").
		Return(interfaces, nil).
		Once()

	got, err := service.New(handle).GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlp2s0", "wlp3s0"}, got)
}

func TestGetNamesEmpty(t *testing.T) {
	handle := NewMockWiFiHandle(t)

	handle.On("Interfaces").
		Return(nil, nil).
		Once()

	got, err := service.New(handle).GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{}, got)
}

func TestGetNamesError(t *testing.T) {
	handle := NewMockWiFiHandle(t)

	failure := errors.New("adapter unavailable")

	handle.On("Interfaces").
		Return(nil, failure).
		Once()

	got, err := service.New(handle).GetNames()

	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "getting interfaces:")
	require.Nil(t, got)
}

func TestGetAddressesSuccess(t *testing.T) {
	handle := NewMockWiFiHandle(t)

	addr := net.HardwareAddr{2, 4, 6, 8, 10, 12}
	other := net.HardwareAddr{2, 4, 6, 8, 10, 14}

	interfaces := []*wifi.Interface{
		{HardwareAddr: addr},
		{HardwareAddr: other},
	}

	handle.On("Interfaces").
		Return(interfaces, nil).
		Once()

	got, err := service.New(handle).GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{addr, other}, got)
}

func TestGetAddressesEmpty(t *testing.T) {
	handle := NewMockWiFiHandle(t)

	handle.On("Interfaces").
		Return(nil, nil).
		Once()

	got, err := service.New(handle).GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{}, got)
}

func TestGetAddressesError(t *testing.T) {
	handle := NewMockWiFiHandle(t)

	failure := errors.New("adapter unavailable")

	handle.On("Interfaces").
		Return(nil, failure).
		Once()

	got, err := service.New(handle).GetAddresses()

	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "getting interfaces:")
	require.Nil(t, got)
}
