package wifi_test

import (
	"net"
	"os"
	"testing"

	"github.com/mdlayher/wifi"
	service "github.com/sfproklyal/task-6/internal/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --name WiFiHandle --testonly --quiet --outpkg wifi_test --output .

func TestGetNames(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	interfaces := []*wifi.Interface{{Name: "wlan1"}, {Name: "wlan0"}}
	handle.On("Interfaces").Return(interfaces, nil).Once()

	names, err := service.New(handle).GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"wlan1", "wlan0"}, names)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	first := net.HardwareAddr{0x02, 0, 0, 0, 0, 1}
	second := net.HardwareAddr{0x02, 0, 0, 0, 0, 2}
	interfaces := []*wifi.Interface{{HardwareAddr: first}, {HardwareAddr: second}}
	handle.On("Interfaces").Return(interfaces, nil).Once()

	addresses, err := service.New(handle).GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
}

func TestNoInterfaces(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, nil).Twice()
	client := service.New(handle)

	names, err := client.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{}, names)

	addresses, err := client.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{}, addresses)
}

func TestInterfacesError(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, os.ErrPermission).Twice()
	client := service.New(handle)

	names, err := client.GetNames()
	require.ErrorIs(t, err, os.ErrPermission)
	require.ErrorContains(t, err, "getting interfaces:")
	require.Nil(t, names)

	addresses, err := client.GetAddresses()
	require.ErrorIs(t, err, os.ErrPermission)
	require.ErrorContains(t, err, "getting interfaces:")
	require.Nil(t, addresses)
}
