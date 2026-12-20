package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "github.com/aliyildirim/task-6/internal/wifi"
)

var errExpected = errors.New("expected error")

type testCase struct {
	name       string
	interfaces []*wifi.Interface
	err        error
	wantAddrs  []net.HardwareAddr
	wantNames  []string
}

func newCases() []testCase {
	firstAddr := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	secondAddr := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

	return []testCase{
		{
			name: "success",
			interfaces: []*wifi.Interface{
				{
					Index:        1,
					Name:         "wlan0",
					HardwareAddr: firstAddr,
					PHY:          1,
					Device:       1,
					Type:         wifi.InterfaceTypeAPVLAN,
					Frequency:    0,
				},
				{
					Index:        2,
					Name:         "wlan1",
					HardwareAddr: secondAddr,
					PHY:          1,
					Device:       2,
					Type:         wifi.InterfaceTypeAPVLAN,
					Frequency:    0,
				},
			},
			err:       nil,
			wantAddrs: []net.HardwareAddr{firstAddr, secondAddr},
			wantNames: []string{"wlan0", "wlan1"},
		},
		{
			name:       "no interfaces",
			interfaces: []*wifi.Interface{},
			err:        nil,
			wantAddrs:  []net.HardwareAddr{},
			wantNames:  []string{},
		},
		{
			name:       "interfaces error",
			interfaces: nil,
			err:        errExpected,
			wantAddrs:  nil,
			wantNames:  nil,
		},
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, testCase := range newCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(testCase.interfaces, testCase.err)

			addrs, err := myWifi.New(handle).GetAddresses()

			if testCase.err != nil {
				require.ErrorIs(t, err, testCase.err)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, addrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.wantAddrs, addrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range newCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(testCase.interfaces, testCase.err)

			names, err := myWifi.New(handle).GetNames()

			if testCase.err != nil {
				require.ErrorIs(t, err, testCase.err)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.wantNames, names)
		})
	}
}
