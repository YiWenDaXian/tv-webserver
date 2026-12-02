package taskrunner

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"scheduler/dbops"
	"sync"
)

func deleteVideo(vid string) error {
	// ossfn := "videos/" + vid
	// bn := "avenssi-videos2"
	// ok := ossops.DeleteObject(ossfn, bn)

	// if !ok {
	// 	log.Printf("Deleting video error, oss operation failed")
	// 	return errors.New("Deleting video error")
	// }
	err := os.Remove(filepath.Join(VIDEO_PATH, filepath.Base(vid)))
	if err != nil && !os.IsNotExist(err) {
		log.Printf("Deleting video error, local operation failed: %v", err)
		return err
	}
	return nil
}

func VideoClearDispatcher(dc dataChan) error {
	res, err := dbops.ReadVideoDeletionRecord(3)
	if err != nil {
		log.Printf("Video clear dispatcher error: %v", err)
		return err
	}

	if len(res) == 0 {
		return errors.New("All tasks finished")
	}

	for _, id := range res {
		dc <- id
	}

	return nil
}

func VideoClearExecutor(dc dataChan) error {
	//var wg sync.WaitGroup

	errMap := &sync.Map{}
	var err error

forloop:
	for {
		select {
		case vid := <-dc:
			go func(id interface{}) {
				if err := deleteVideo(id.(string)); err != nil {
					errMap.Store(id, err)
					return
				}
				if err := dbops.DelVideoDeletionRecord(id.(string)); err != nil {
					errMap.Store(id, err)
					return
				}
			}(vid) //此时vid容易出现闭包  ，如果直接读取 vid 会读取执行时的瞬时状态，应该传入参数
		default:
			break forloop
		}
	}

	errMap.Range(func(k, v interface{}) bool {
		err = v.(error)
		if err != nil {
			return false
		}
		return true
	})

	return err
}
