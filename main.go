package main

import (
	"errors"
	//"os"
	"fmt"
	"github.com/xuri/excelize/v2"
	"reflect"
	"sync"
)

type BkashPaymentFormat struct {
	Name  string `excel:"user name"`
	Phone string `excel:"user phone"`
}

type NagadPaymentFormat struct {
	Name  string `excel:"user name"`
	Phone string `excel:"user phone"`
}

func TransformBankExcel(f *excelize.File, sheetName string, d interface{}, mu *sync.RWMutex, wg *sync.WaitGroup) error {
	slice := reflect.TypeOf(d)

	defer wg.Done()

	aStruct := slice.Elem().Elem()
	// write header row from struct field name
	for i := 0; i < aStruct.NumField(); i++ {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		mu.Lock()
		err := f.SetCellValue(sheetName, cell, aStruct.Field(i).Tag.Get("excel"))
		mu.Unlock()
		if err != nil {
			return err
		}
	}

	vSlice := reflect.ValueOf(d)
	// write rest of rows
	for rowIdx := 0; rowIdx < vSlice.Len(); rowIdx++ {
		v := vSlice.Index(rowIdx).Elem()
		for colIdx := 0; colIdx < v.NumField(); colIdx++ {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+2)
			mu.Lock()
			err := f.SetCellValue(sheetName, cell, v.Field(colIdx).Interface())
			mu.Unlock()
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// CheckExpectedType check interface is slice of pointer of struct or not
func CheckExpectedType(data interface{}) bool {
	sliceType := reflect.TypeOf(data)

	if sliceType.Kind() != reflect.Slice {
		fmt.Println("expected a slice, but type is ", sliceType.Kind())
		return false
	}
	if sliceType.Elem().Kind() != reflect.Ptr {
		fmt.Println("expect ptr, but type is ", sliceType.Elem().Kind())
		return false
	}
	if sliceType.Elem().Elem().Kind() != reflect.Struct {
		fmt.Println("expected a struct, but type is ", sliceType.Elem().Elem().Kind())
		return false
	}
	return true
}

func TransformStructToExcelBytes(dataMap map[string]interface{}) ([]byte, error) {
	locker := &sync.RWMutex{}
	var wg sync.WaitGroup
	f := excelize.NewFile()
	for sheetName, data := range dataMap {
		if ok := CheckExpectedType(data); !ok {
			return nil, errors.New("data type not expected")
		}
		_, err := f.NewSheet(sheetName)
		if err != nil {
			return nil, err
		}
		wg.Add(1)
		go TransformBankExcel(f, sheetName, dataMap[sheetName], locker, &wg)
	}
	wg.Wait()

	buffer, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func main() {
	bkashData := make([]*BkashPaymentFormat, 0)
	bkashData = append(bkashData, &BkashPaymentFormat{
		Name:  "Emon",
		Phone: "01745551363",
	})
	bkashData = append(bkashData, &BkashPaymentFormat{
		Name:  "Rashed",
		Phone: "01745551373",
	})

	nagadData := make([]*NagadPaymentFormat, 0)
	nagadData = append(nagadData, &NagadPaymentFormat{
		Name:  "Emon",
		Phone: "01745551363",
	})
	nagadData = append(nagadData, &NagadPaymentFormat{
		Name:  "Rashed",
		Phone: "01745551373",
	})

	datamap := map[string]interface{}{
		"bkash": bkashData,
		"nagad": nagadData,
	}

	locker := &sync.RWMutex{}
	var wg sync.WaitGroup
	f := excelize.NewFile()
	for sheetName, data := range datamap {
		if ok := CheckExpectedType(data); !ok {
			return
		}
		_, err := f.NewSheet(sheetName)
		if err != nil {
			return
		}
		wg.Add(1)
		go TransformBankExcel(f, sheetName, datamap[sheetName], locker, &wg)
	}
	wg.Wait()
	err := f.SaveAs("hello.xlsx")
	if err != nil {
		return
	}
}
