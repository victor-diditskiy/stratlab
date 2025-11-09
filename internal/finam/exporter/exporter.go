package exporter

import (
	"bufio"
	"context"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"log"
	"os"
	"time"
)

type Exporter struct {
}

func NewExporter() *Exporter {
	return &Exporter{}
}

func (e *Exporter) ExportToFile(ctx context.Context, ticker string, prices []*store.Price, targetFile string) error {
	file, err := os.OpenFile(fmt.Sprintf("%s/%s.%d.txt", consts.FinamExportDir, targetFile, time.Now().Unix()), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("failed opening file: %s", err)
	}
	defer file.Close()

	// Create a new buffered writer
	writer := bufio.NewWriter(file)

	_, err = writer.WriteString(consts.TitleRow)
	if err != nil {
		log.Fatalf("failed writing title to file: %s", err)
	}

	for _, price := range prices {
		row := fmt.Sprintf("%s, %d, %s, %s, %f, %f, %f, %f, %d",
			ticker,
			1,
			price.Datetime.Format("060102"),
			price.Datetime.Format("150405"),
			price.Open,
			price.High,
			price.Low,
			price.Close,
			price.Vol,
		)
		_, err = writer.WriteString(row + "\r\n")
		if err != nil {
			log.Fatalf("failed writing to file: %s", err)
		}
	}

	err = writer.Flush()
	if err != nil {
		log.Fatalf("failed flushing buffer: %s", err)
	}

	return nil
}
