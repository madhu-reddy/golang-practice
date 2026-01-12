package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/route53"
)

func main() {
	// Replace with your AWS credentials and region
	awsSession := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-east-1"),
	}))

	r53Client := route53.New(awsSession)

	// Replace with the path to your text file
	filePath := "madhu.txt"

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)

		if len(fields) != 3 {
			fmt.Println("Invalid line:", line)
			continue
		}

		zoneName := fields[0]
		recordName := fields[1]
		txtValue := fields[2]

		updateTXTRecord(r53Client, zoneName, recordName, txtValue)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}
}

func updateTXTRecord(r53Client *route53.Route53, zoneName, recordName, txtValue string) {
	listHostedZonesInput := &route53.ListHostedZonesByNameInput{
		DNSName:  aws.String(zoneName),
		MaxItems: aws.String("1"),
	}
	//fmt.Println(listHostedZonesInput)
	zones, err := r53Client.ListHostedZonesByName(listHostedZonesInput)
	if err != nil {
		fmt.Println("Error listing hosted zones:", err)
		return
	}
	//fmt.Println(zones)

	if len(zones.HostedZones) == 0 {
		fmt.Println("Zone not found:", zoneName)
		return
	}

	zoneID := zones.HostedZones[0].Id

	changeBatch := &route53.ChangeBatch{
		Changes: []*route53.Change{
			{
				Action: aws.String("UPSERT"),
				ResourceRecordSet: &route53.ResourceRecordSet{
					Name: aws.String(recordName),
					Type: aws.String("TXT"),
					TTL:  aws.Int64(300), // TTL in seconds
					ResourceRecords: []*route53.ResourceRecord{
						{
							Value: aws.String(fmt.Sprintf(`"%s"`, txtValue)),
						},
					},
				},
			},
		},
	}

	changeResourceRecordSetsInput := &route53.ChangeResourceRecordSetsInput{
		HostedZoneId: zoneID,
		ChangeBatch:  changeBatch,
	}

	_, err = r53Client.ChangeResourceRecordSets(changeResourceRecordSetsInput)
	if err != nil {
		fmt.Println("Error updating TXT record:", err)
		return
	}

	fmt.Printf("TXT record updated successfully for %s in zone %s\n", recordName, zoneName)
}
