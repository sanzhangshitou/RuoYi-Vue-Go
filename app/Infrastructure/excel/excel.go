// Package excel Excel 导入导出（对应 Java 版 POI + ExcelUtil + @Excel 注解，基于 excelize）。
// 模型字段通过 `excel:"列名"` 标签声明导出列；导入按列名反填。
package excel

import (
	"fmt"
	"io"
	"reflect"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// 日期时间格式（与 Java 版 jackson 格式一致）
const dateTimeLayout = "2006-01-02 15:04:05"

// Export 导出数据到 Excel（对应 ExcelUtil.exportExcel）
// list 元素需为结构体，导出列由 excel tag 决定
func Export(c *gin.Context, list any, sheetName, filename string) error {
	f := excelize.NewFile()
	defer f.Close()

	// 新建文件默认只有 Sheet1，目标工作表不存在时需先创建（否则写入报 ErrSheetNotExist）
	if defaultSheet := f.GetSheetName(0); defaultSheet != sheetName {
		if _, err := f.NewSheet(sheetName); err != nil {
			return err
		}
		_ = f.DeleteSheet(defaultSheet)
	}

	headers, indices, err := parseTags(list)
	if err != nil {
		return err
	}
	// 写表头
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, h)
	}
	// 写数据
	v := reflect.ValueOf(list)
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		for row := 0; row < v.Len(); row++ {
			item := v.Index(row)
			for col, fieldIndex := range indices {
				cell, _ := excelize.CoordinatesToCellName(col+1, row+2)
				f.SetCellValue(sheetName, cell, formatValue(item.Field(fieldIndex)))
			}
		}
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s.xlsx", filename))
	return f.Write(c.Writer)
}

// Import 导入 Excel（对应 ExcelUtil.importExcel），返回解析后的结构体切片
func Import[T any](r io.Reader, sheetName string) ([]T, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, err
	}
	if len(rows) < 1 {
		return nil, fmt.Errorf("导入数据为空")
	}
	// 表头列名 → tag 映射
	var zero T
	t := reflect.TypeOf(zero)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	headerMap := map[int]string{}
	for i, h := range rows[0] {
		headerMap[i] = h
	}
	var result []T
	for _, row := range rows[1:] {
		item := reflect.New(t).Elem()
		for i, val := range row {
			colName := headerMap[i]
			if colName == "" {
				continue
			}
			assignField(item, colName, val)
		}
		result = append(result, item.Interface().(T))
	}
	return result, nil
}

// parseTags 解析 excel 标签：返回表头与字段索引
func parseTags(list any) ([]string, []int, error) {
	var headers []string
	var indices []int
	v := reflect.ValueOf(list)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, nil, fmt.Errorf("list 必须是切片")
	}
	t := reflect.TypeOf(list)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Slice {
		return nil, nil, fmt.Errorf("list 必须是切片")
	}
	elem := t.Elem()
	if elem.Kind() == reflect.Ptr {
		elem = elem.Elem()
	}
	if elem.Kind() != reflect.Struct {
		return nil, nil, fmt.Errorf("list 元素必须是结构体")
	}
	// 递归收集字段（含嵌入 Base）
	collectFields(elem, &headers, &indices)
	if len(headers) == 0 {
		return nil, nil, fmt.Errorf("未找到 excel 标签字段")
	}
	return headers, indices, nil
}

func collectFields(t reflect.Type, headers *[]string, indices *[]int) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.Anonymous {
			collectFields(field.Type, headers, indices)
			continue
		}
		tag := field.Tag.Get("excel")
		if tag != "" && field.Tag.Get("excelIgnore") == "" {
			*headers = append(*headers, tag)
			*indices = append(*indices, i)
		}
	}
}

func formatValue(v reflect.Value) any {
	if !v.IsValid() || isEmptyValue(v) {
		return ""
	}
	if v.Kind() == reflect.Ptr {
		return formatValue(v.Elem())
	}
	switch val := v.Interface().(type) {
	case time.Time:
		return val.Format(dateTimeLayout)
	case *time.Time:
		return val.Format(dateTimeLayout)
	default:
		return val
	}
}

func assignField(item reflect.Value, colName, val string) {
	t := item.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.Anonymous {
			assignField(item.Field(i), colName, val)
			continue
		}
		if field.Tag.Get("excel") == colName {
			setValue(item.Field(i), val)
			return
		}
	}
}

func setValue(fv reflect.Value, val string) {
	if !fv.CanSet() {
		return
	}
	switch fv.Kind() {
	case reflect.String:
		fv.SetString(val)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if n, err := strconv.ParseInt(val, 10, 64); err == nil {
			fv.SetInt(n)
		}
	case reflect.Float32, reflect.Float64:
		if n, err := strconv.ParseFloat(val, 64); err == nil {
			fv.SetFloat(n)
		}
	case reflect.Bool:
		if b, err := strconv.ParseBool(val); err == nil {
			fv.SetBool(b)
		}
	}
}

func isEmptyValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Interface, reflect.Ptr:
		return v.IsNil()
	}
	return false
}
