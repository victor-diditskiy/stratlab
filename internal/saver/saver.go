package saver

import (
	"fmt"
	"os"
	"strings"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
)

func SaveToFile(filename string, dir string, dataset [][]string) error {
	var data = consts.TitleRow
	for i := len(dataset) - 1; i >= 0; i-- {
		data += strings.Join(dataset[i], "\r\n")
	}

	err := os.WriteFile(fmt.Sprintf("%s/%s", dir, filename), []byte(data), 0777)
	if err != nil {
		panic(errors.Wrapf(err, "failed to write to file %s", consts.TargetFile))
	}

	return nil
}
