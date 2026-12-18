package cloud66

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type jobRequest struct {
	method string
	path   string
	body   string
}

func newJobTestClient(t *testing.T, captured *jobRequest, status int, response string) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := ioutil.ReadAll(r.Body)
		if err != nil {
			t.Errorf("reading request body: %v", err)
		}
		*captured = jobRequest{method: r.Method, path: r.URL.Path, body: string(raw)}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)
	return &Client{URL: server.URL, UserAgent: "cloud66-test"}
}

func TestCopyJobReturnsTheNewJobAndItsServer(t *testing.T) {
	var captured jobRequest
	client := newJobTestClient(t, &captured, 200, `{"response":{"ok":true,"message":"Job copied",
		"job":{"uid":"job-new","name":"cleanup","type":"DockerHostTaskJob","cron":"0 * * * *","status":0,"paused":true,"params":{"command":"ls"}},
		"server_uid":"srv-1","server_name":"orca","warning":"check the job"}}`)
	serverUid := "srv-1"

	result, err := client.CopyJob("stack-a", "job-old", "stack-b", &serverUid)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := jobRequest{"POST", "/stacks/stack-a/jobs/job-old/copy.json", `{"target_stack_id":"stack-b","server_uid":"srv-1"}`}
	if captured != want {
		t.Errorf("got request %+v, want %+v", captured, want)
	}
	if job, ok := result.Job.(*DockerHostTaskJob); !ok || job.Uid != "job-new" || job.Command != "ls" {
		t.Errorf("got job %#v, want the DockerHostTaskJob job-new", result.Job)
	}
	if !result.Job.GetBasicJob().Paused {
		t.Error("the copy of a paused job is not reported as paused")
	}
	if !result.Status || result.Message != "Job copied" || result.ServerUid != "srv-1" || result.ServerName != "orca" || result.Warning != "check the job" {
		t.Errorf("got result %+v", result)
	}
}

func TestCopyJobWithoutAServer(t *testing.T) {
	var captured jobRequest
	client := newJobTestClient(t, &captured, 200, `{"response":{"ok":true,"message":"Job copied",
		"job":{"uid":"job-new","name":"cleanup","type":"KubesCronJob","cron":"0 * * * *","status":0,"params":{}}}}`)

	result, err := client.CopyJob("stack-a", "job-old", "stack-b", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if captured.body != `{"target_stack_id":"stack-b"}` {
		t.Errorf("got body %s, want only target_stack_id", captured.body)
	}
	if result.Job.GetBasicJob().Paused {
		t.Error("an active job is reported as paused")
	}
	if result.Job.GetBasicJob().Uid != "job-new" || result.ServerUid != "" || result.ServerName != "" || result.Warning != "" {
		t.Errorf("got result %+v", result)
	}
}

func TestJobCopyResultEncodesWithTheNamesOfTheApi(t *testing.T) {
	encoded, err := json.Marshal(JobCopyResult{ServerUid: "srv-1", ServerName: "orca", Warning: "check the job"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := `{"ok":false,"message":"","job":null,"server_uid":"srv-1","server_name":"orca","warning":"check the job"}`
	if string(encoded) != want {
		t.Errorf("got %s, want %s", encoded, want)
	}
}

func TestCopyJobReturnsTheReasonOfARefusal(t *testing.T) {
	var captured jobRequest
	client := newJobTestClient(t, &captured, 400, `{"error":"bad_request","error_description":"Bad Request","details":"Backup jobs can not be copied"}`)

	result, err := client.CopyJob("stack-a", "job-old", "stack-b", nil)
	if err == nil || !strings.Contains(err.Error(), "Backup jobs can not be copied") {
		t.Fatalf("got error %v, want the api's reason", err)
	}
	if result != nil {
		t.Errorf("got result %+v, want nil", result)
	}
}

func TestDeleteJob(t *testing.T) {
	var captured jobRequest
	client := newJobTestClient(t, &captured, 200, `{"response":{"ok":true,"message":"Job deleted","job_uid":"job-old","warning":"cleaning up failed"}}`)

	result, err := client.DeleteJob("stack-a", "job-old")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := jobRequest{"DELETE", "/stacks/stack-a/jobs/job-old.json", ""}
	if captured != want {
		t.Errorf("got request %+v, want %+v", captured, want)
	}
	if !result.Status || result.JobUid != "job-old" || result.Warning != "cleaning up failed" {
		t.Errorf("got result %+v", result)
	}
}

func TestDeleteJobReturnsTheReasonOfARefusal(t *testing.T) {
	var captured jobRequest
	client := newJobTestClient(t, &captured, 400, `{"error":"bad_request","details":"Backup jobs can not be deleted as jobs"}`)

	result, err := client.DeleteJob("stack-a", "job-old")
	if err == nil || !strings.Contains(err.Error(), "Backup jobs can not be deleted as jobs") {
		t.Fatalf("got error %v, want the api's reason", err)
	}
	if result != nil {
		t.Errorf("got result %+v, want nil", result)
	}
}
