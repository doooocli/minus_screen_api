package javaSerializeJavaIO

import "io"
import (
	"fmt"
	"minus_screen_report/pkg/lib/log"
)

// JavaArrayList
type JavaArrayList struct {
	Size int
	Eles []any
}

// Deserialize
func (arrList *JavaArrayList) Deserialize(reader io.Reader, refs []*JavaReferenceObject) error {
	// start with size
	if ui, err := ReadUint32(reader); err != nil {
		return err
	} else {
		arrList.Size = int(ui)
	}
	// TC_BLOCKDATA
	if b, err := ReadNextByte(reader); err != nil {
		return err
	} else if b != TC_BLOCKDATA {
		return fmt.Errorf("There should be TC_BLOCKDATA, but got 0x%x", b)
	}
	// should follow by 0x04, 表示4字节后是所有的elements
	if b, err := ReadNextByte(reader); err != nil {
		return err
	} else if b != 0x04 {
		return fmt.Errorf("There should be 0x04, but got 0x%x", b)
	}
	if ui, err := ReadUint32(reader); err != nil {
		return err
	} else if arrList.Size != int(ui) {
		return fmt.Errorf("Size should be %d, but got %d", arrList.Size, ui)
	}
	// now it's the data
	arrList.Eles = make([]any, 0, arrList.Size)

	for i := 0; i < arrList.Size; i += 1 {

		if ele, err := ReadNextEle(reader, refs); err != nil {
			log.Err("[JavaArrayList] Error when read %d element: %v\n", i, err)
			return err
		} else {
			arrList.Eles = append(arrList.Eles, ele.JsonMap())
		}
	}
	// TC_ENDBLOCKDATA
	// must be 0x78 TC_ENDBLOCKDATA
	if b, err := ReadNextByte(reader); err != nil {
		return err
	} else if b != TC_ENDBLOCKDATA {
		return fmt.Errorf("There should be TC_ENDBLOCKDATA, but got 0x%x", b)
	}

	return nil
}

// JsonMap just return list's elements
func (arrList *JavaArrayList) JsonMap() any {
	return arrList.Eles
}

// JavaLinkedList
type JavaLinkedList struct {
	Size int
	Eles []any
}

// Deserialize
func (linkedList *JavaLinkedList) Deserialize(reader io.Reader, refs []*JavaReferenceObject) error {
	// TC_BLOCKDATA
	if b, err := ReadNextByte(reader); err != nil {
		return err
	} else if b != TC_BLOCKDATA {
		return fmt.Errorf("There should be TC_BLOCKDATA, but got 0x%x", b)
	}
	// should follow by 0x04, 表示4字节后是所有的elements
	if b, err := ReadNextByte(reader); err != nil {
		return err
	} else if b != 0x04 {
		return fmt.Errorf("There should be 0x04, but got 0x%x", b)
	}
	if ui, err := ReadUint32(reader); err != nil {
		return err
	} else {
		linkedList.Size = int(ui)
	}
	// now it's the data
	linkedList.Eles = make([]any, 0, linkedList.Size)

	for i := 0; i < linkedList.Size; i += 1 {

		if ele, err := ReadNextEle(reader, refs); err != nil {
			log.Err("[JavaLinkedList] Error when read %d element: %v\n", i, err)
			return err
		} else {
			linkedList.Eles = append(linkedList.Eles, ele.JsonMap())
		}
	}
	// TC_ENDBLOCKDATA
	// must be 0x78 TC_ENDBLOCKDATA
	if b, err := ReadNextByte(reader); err != nil {
		return err
	} else if b != TC_ENDBLOCKDATA {
		return fmt.Errorf("There should be TC_ENDBLOCKDATA, but got 0x%x", b)
	}

	return nil
}

// JsonMap just return list's elements
func (linkedList *JavaLinkedList) JsonMap() any {
	return linkedList.Eles
}

func (linkedList *JavaLinkedList) Serialize(writer io.Writer, refs []*JavaReferenceObject) error {
	return fmt.Errorf("to be continued....")
}
func (arrayList *JavaArrayList) Serialize(writer io.Writer, refs []*JavaReferenceObject) error {
	return fmt.Errorf("to be continued....")
}
