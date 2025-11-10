package output

import (
	"encoding/csv"
	"fmt"
	"os"
	"qsim/internal/task"
	"strconv"
	"strings"
)

// WriteCSV writes task data to a CSV file
func WriteCSV(tasks []*task.Task, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"ID",
		"ProcessingDuration",
		"ArrivalTime",
		"EnqueueTime",
		"ProcessingStartTime",
		"CompletionTime",
		"Type",
		"QueueingDelay",
		"WaitingTime",
		"ResponseTime",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write task data
	for _, t := range tasks {
		record := []string{
			strconv.FormatInt(t.ID, 10),
			strconv.FormatInt(t.ProcessingDuration, 10),
			strconv.FormatInt(t.ArrivalTime, 10),
			strconv.FormatInt(t.EnqueueTime, 10),
			strconv.FormatInt(t.ProcessingStartTime, 10),
			strconv.FormatInt(t.CompletionTime, 10),
			t.Type,
			strconv.FormatInt(t.QueueingDelay, 10),
			strconv.FormatInt(t.WaitingTime(), 10),
			strconv.FormatInt(t.ResponseTime(), 10),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

// PrintStatistics prints processing time distribution and statistics to stdout
func PrintStatistics(tasks []*task.Task) {
	if len(tasks) == 0 {
		fmt.Println("No tasks to analyze.")
		return
	}

	// Collect completed tasks
	completedTasks := make([]*task.Task, 0)
	for _, t := range tasks {
		if t.IsCompleted() {
			completedTasks = append(completedTasks, t)
		}
	}

	if len(completedTasks) == 0 {
		fmt.Println("No completed tasks to analyze.")
		return
	}

	fmt.Println("\n=== Simulation Statistics ===")
	fmt.Printf("Total tasks: %d\n", len(tasks))
	fmt.Printf("Completed tasks: %d\n", len(completedTasks))

	// Processing time statistics
	processingTimes := make([]int64, len(completedTasks))
	for i, t := range completedTasks {
		processingTimes[i] = t.ProcessingDuration
	}

	fmt.Println("\n--- Processing Time Distribution ---")
	printDistribution(processingTimes, "Processing Duration")

	// Response time statistics
	responseTimes := make([]int64, len(completedTasks))
	for i, t := range completedTasks {
		responseTimes[i] = t.ResponseTime()
	}

	fmt.Println("\n--- Response Time Distribution ---")
	printDistribution(responseTimes, "Response Time")

	// Waiting time statistics
	waitingTimes := make([]int64, len(completedTasks))
	for i, t := range completedTasks {
		waitingTimes[i] = t.WaitingTime()
	}

	fmt.Println("\n--- Waiting Time Distribution ---")
	printDistribution(waitingTimes, "Waiting Time")

	// Calculate and print mean, min, max
	fmt.Println("\n--- Summary Statistics ---")
	printStats(processingTimes, "Processing Duration")
	printStats(responseTimes, "Response Time")
	printStats(waitingTimes, "Waiting Time")
}

func printDistribution(values []int64, label string) {
	if len(values) == 0 {
		return
	}

	// Create histogram
	min, max := values[0], values[0]
	for _, v := range values {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}

	// Use 10 bins for histogram
	numBins := 10
	if max-min < int64(numBins) {
		numBins = int(max - min + 1)
	}
	if numBins == 0 {
		numBins = 1
	}

	bins := make([]int, numBins)
	binSize := (max - min + 1) / int64(numBins)
	if binSize == 0 {
		binSize = 1
	}

	for _, v := range values {
		bin := int((v - min) / binSize)
		if bin >= numBins {
			bin = numBins - 1
		}
		bins[bin]++
	}

	// Print histogram
	for i, count := range bins {
		binStart := min + int64(i)*binSize
		binEnd := min + int64(i+1)*binSize - 1
		if i == numBins-1 {
			binEnd = max
		}
		bar := strings.Repeat("█", count*50/len(values))
		if len(bar) == 0 && count > 0 {
			bar = "▏"
		}
		fmt.Printf("[%4d - %4d]: %s (%d)\n", binStart, binEnd, bar, count)
	}
}

func printStats(values []int64, label string) {
	if len(values) == 0 {
		return
	}

	var sum int64
	min, max := values[0], values[0]
	for _, v := range values {
		sum += v
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}

	mean := float64(sum) / float64(len(values))

	// Calculate variance
	var variance float64
	for _, v := range values {
		diff := float64(v) - mean
		variance += diff * diff
	}
	variance /= float64(len(values))
	stdDev := variance

	fmt.Printf("%s - Mean: %.2f, Min: %d, Max: %d, StdDev: %.2f\n",
		label, mean, min, max, stdDev)
}

