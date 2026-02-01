package integration

import (
	"context"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/gopcua/opcua"
)

func TestMQTTConnection(t *testing.T) {
	// MQTT Public Test Server
	broker := "tcp://test.mosquitto.org:1883"
	opts := mqtt.NewClientOptions().AddBroker(broker).SetClientID("machinebeat-integration-test")
	opts.SetConnectTimeout(5 * time.Second)

	client := mqtt.NewClient(opts)
	token := client.Connect()
	if token.WaitTimeout(10*time.Second) && token.Error() != nil {
		t.Fatalf("MQTT Connection failed to %s: %v", broker, token.Error())
	}
	if !client.IsConnected() {
		t.Fatalf("MQTT Client is not connected")
	}
	defer client.Disconnect(250)
	t.Logf("Successfully connected to MQTT broker: %s", broker)
}

func TestOPCUAConnection(t *testing.T) {
	// OPC UA Public Test Server
	endpoint := "opc.tcp://opcuaserver.com:48010"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	c, err := opcua.NewClient(endpoint, opcua.SecurityMode(opcua.SecurityModeNone))
	if err != nil {
		t.Fatalf("Failed to create OPCUA client: %v", err)
	}
	if err := c.Connect(ctx); err != nil {
		t.Skipf("OPC UA Connection failed (might be offline): %v", err) // Skip if flaky public server
	} else {
		defer c.Close(ctx)
		t.Logf("Successfully connected to OPC UA server: %s", endpoint)
	}
}
