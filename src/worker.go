// The background worker: the same program, run as a separate process (docker compose service "worker")
// with ROLE=worker, which calls runWorker instead of starting the web server. It has nothing to do yet.
//
// TODO(05): take welcome emails off the "welcome" queue (see queue.go) and send them (mail.go). Think about:
//   - the provider fails about 1 send in 20 with "try again later", and some addresses never work;
//   - the grader kills this worker in the middle of the test. A message it was sending comes back. Then what?
package main

import (
	"log"
	"time"
)

func runWorker() {
	log.Println("worker: nothing to do yet")
	for {
		time.Sleep(time.Hour) // stay alive
	}
}
