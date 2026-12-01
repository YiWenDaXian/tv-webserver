package taskrunner

import "log"

// Runner 是一个基于 channel 的任务调度执行单元。
//
// 它内部维护一条"调度(dispatch) -> 执行(execute)"的循环流水线：
//
//	Controller 收到 READY_TO_DISPATCH
//	    │
//	    ▼
//	Dispatcher(r.Data)   把一批数据填进 Data 通道（生产者）
//	    │ 成功
//	    ▼
//	Controller 收到 READY_TO_EXECUTE
//	    │
//	    ▼
//	Executor(r.Data)     消费 Data 通道里的数据（消费者）
//	    │ 成功
//	    ▼
//	回到 READY_TO_DISPATCH，周而复始
//
// Dispatcher 或 Executor 任一返回错误，都会向 Error 通道发送 CLOSE，
// startDispatch 的 goroutine 收到后退出整个循环，流水线停止。
//
// 典型用途：scheduler 定时批量读取视频目录，把待处理的视频 id 写入 Data，
// 由 Executor 逐个消费（例如删除超时视频）。
type Runner struct {
	Controller controlChan // 控制通道：传递 READY_TO_DISPATCH / READY_TO_EXECUTE 两种状态信号，驱动状态机流转
	Error      controlChan // 错误通道：收到 CLOSE 时终止整个调度循环（容量为 1，避免发送方阻塞）
	Data       dataChan    // 数据通道：Dispatcher 生产、Executor 消费的任务数据队列
	dataSize   int         // Data 通道的缓冲容量，即单批最多能积压多少条任务数据
	longLived  bool        // true 表示循环结束后不关闭各通道（Runner 会被复用/长期持有）
	Dispatcher fn          // 生产者：把一批待处理数据写入 Data 通道
	Executor   fn          // 消费者：从 Data 通道逐条取出并处理数据
}

// NewRunner 创建一个 Runner。
//
// size:      Data 通道的缓冲大小，决定一批任务最多积压多少条；
// longlived: 为 true 时 startDispatch 结束后不关闭 Controller/Error/Data，
// 适合常驻进程；为 false 时用完即关，调用方不可再复用这些通道；
// d / e:     Dispatcher 与 Executor，分别负责任务的生产和消费。
func NewRunner(size int, longlived bool, d fn, e fn) *Runner {
	return &Runner{
		Controller: make(chan string, 1),
		Error:      make(chan string, 1),
		Data:       make(chan interface{}, size),
		longLived:  longlived,
		dataSize:   size,
		Dispatcher: d,
		Executor:   e,
	}
}

// startDispatch 启动调度循环（需在独立的 goroutine 中运行）。
//
// 状态机由 Controller 通道驱动，在 READY_TO_DISPATCH 与 READY_TO_EXECUTE
// 两个状态之间交替执行 Dispatcher 和 Executor；任一环节失败都会向 Error
// 通道发送 CLOSE 信号，本方法收到后返回，循环结束。
//
// 注意：
//   - 若 longLived 为 false，返回前会关闭全部三个通道，释放资源；
//   - 当前 select 带有 default 分支，通道空闲时会进入忙轮询
//     （打印 "empty 任务" 日志），CPU 会被空转消耗，见下方 TODO。
func (r *Runner) startDispatch() {
	// 循环结束时按需关闭通道。
	// 注意：Controller/Error 的容量是 1，这里没有 goroutine 还在向它们发送，
	// 因此直接 close 不会 panic；但 longLived 模式下调用方仍可能持有通道，
	// 此时保持打开状态，交由外部负责生命周期。
	defer func() {
		if !r.longLived {
			close(r.Controller)
			close(r.Data)
			close(r.Error)
		}
	}()

	for {
		select {
		case c := <-r.Controller:
			if c == READY_TO_DISPATCH {
				// 派发阶段：Dispatcher 向 Data 通道填充本批任务数据
				err := r.Dispatcher(r.Data)
				if err != nil {
					// 生产失败：通知 Error 通道关闭整个调度循环
					r.Error <- CLOSE
				} else {
					// 生产成功：切换到执行阶段
					r.Controller <- READY_TO_EXECUTE
				}
			}

			if c == READY_TO_EXECUTE {
				// 执行阶段：Executor 消费 Data 通道中的任务数据
				err := r.Executor(r.Data)
				if err != nil {
					log.Printf("Executor received: %v", err)
					// 消费失败：关闭整个调度循环
					r.Error <- CLOSE
				} else {
					// 消费成功：回到派发阶段，处理下一批
					r.Controller <- READY_TO_DISPATCH
				}
			}

		case e := <-r.Error:
			if e == CLOSE {
				// 收到关闭信号，退出调度循环（defer 中按需关闭通道）

				return
			}

		default:
			// 忙轮询：default 分支使得通道空闲时循环不阻塞。
			// 这里保留一条日志方便观察，但要注意它会空转 CPU，
			// 生产环境建议去掉 default，或改成 time.After 定时唤醒。

		}
	}
}

func (r *Runner) StartAll() {
	r.Controller <- READY_TO_DISPATCH
	r.startDispatch()
}
