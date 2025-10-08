package main

import (
	"fmt"
	"os"

	"gitlab.com/gomidi/midi/v2"
	_ "gitlab.com/gomidi/midi/v2/drivers/rtmididrv" // autoregisters driver
)

const SysexMessageStart = 0xF0
const SysexMessageEnd = 0xF7
const DeviceName = "VoiceLive 3"
const DeviceSysexId = 0x0 // Sysex ID for VoiceLive 3 (from MIDI setup menu on device)
const DeviceId = 0x6D     // VoiceLive 3 device ID
const PacketsPerStep = 10 // Each step in a preset consists of 10 data sysex messages.

func main() {
	defer midi.CloseDriver()

	in, err := midi.FindInPort(DeviceName)
	if err != nil {
		fmt.Printf("Can't find %s input port.\n", DeviceName)
		return
	}
	in.Open()
	defer in.Close()

	out, err := midi.FindOutPort(DeviceName)
	if err != nil {
		fmt.Printf("Can't find %s output port.\n", DeviceName)
		return
	}
	out.Open()
	defer out.Close()

	const RequestPresetMessageId = 0x45   // message ID to request a preset
	const NotificationMessageId = 0x34    // message ID for notifications from the device
	const PresetHeaderMessageId = 0x20    // message ID indicating the start of preset data
	const PresetDataMessageId = 0x21      // message ID for chunks of preset data
	const NoSuchPresetNotification = 0x02 // notification code for "no such preset"

	dataPackets := make([][]byte, 0)
	// VoiceLive can store 500 presets, numbered 1-500.
	// Note that sysex messages do NOT use zero-based indexing.
	for i := 1; i <= 500; i++ {
		fmt.Printf("\nFetching Preset %d\n", i)
		// Request preset information
		requestPresetMessageBytes := []byte{SysexMessageStart, 0x00, 0x01, 0x38, DeviceSysexId, DeviceId, RequestPresetMessageId, byte(i >> 7), byte(i & 0x7F), SysexMessageEnd}
		out.Send(requestPresetMessageBytes)
		// See if we receive a response
		dataPacketCounter := 0
		expectedDataPackets := 0
		unknownDataReceived := false
		presetExistsChannel := make(chan bool)
		allDataPacketsReceivedChannel := make(chan bool)
		stop, err := midi.ListenTo(in, func(msg midi.Message, milliseconds int32) {
			var bt []byte
			if msg.GetSysEx(&bt) {
				switch bt[5] {
				case NotificationMessageId:
					if bt[6] == NoSuchPresetNotification {
						fmt.Printf("Received NoSuchPreset notification ...")
						presetExistsChannel <- false
						return
					}
				case PresetHeaderMessageId:
					presetExistsChannel <- true
					expectedDataPackets = int(bt[29]) * PacketsPerStep
					fmt.Printf("Received Preset Header sysex data ... expecting %d preset data packets.\n", expectedDataPackets)
					dataPackets = append(dataPackets, bt)
				case PresetDataMessageId:
					dataPacketCounter++
					fmt.Printf("D%d ", dataPacketCounter)
					dataPackets = append(dataPackets, bt)
					if dataPacketCounter == expectedDataPackets {
						allDataPacketsReceivedChannel <- true
					}
				default:
					fmt.Printf("\n!! Received unknown sysex data ...")
					unknownDataReceived = true
					return
				}
			}
		}, midi.UseSysEx())
		if err != nil {
			fmt.Printf("\nListening error: %s", err)
			return
		}
		presetExists := <-presetExistsChannel
		if presetExists {
			<-allDataPacketsReceivedChannel
		}
		stop()
		if unknownDataReceived {
			fmt.Printf("\nListening error: Unknown data received")
			return
		}
	}

	// Now write all received data to a file
	fmt.Printf("\nWriting data to vl3dump.syx\n")
	err = writeVL3DumpFile("vl3dump.syx", dataPackets)
	if err != nil {
		fmt.Printf("Error writing dump file: %s\n", err)
		return
	}
}

func writeVL3DumpFile(filename string, dataPackets [][]byte) error {
	// Create and open the file
	file, err := os.Create(filename)
	// Write the data packets to the file in the expected format
	if err != nil {
		return err
	}
	defer file.Close()
	for _, packet := range dataPackets {
		packetWithStartAndEndBytes := append([]byte{SysexMessageStart}, packet...)
		packetWithStartAndEndBytes = append(packetWithStartAndEndBytes, SysexMessageEnd)
		_, err := file.Write(packetWithStartAndEndBytes)
		if err != nil {
			return err
		}
	}
	return nil
}
