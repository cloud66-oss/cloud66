package cloud66

import "strconv"
import "encoding/json"
import "fmt"

var JobStatus = map[int]string{
	0: "Updated", // ST_UPDATED
	1: "Started", // ST_STARTED
	2: "Success", // ST_SUCCESS
	3: "Failed",  // ST_FAILED
}

type basicJob struct {
	Id        int             `json:"id"`
	Uid       string          `json:"uid"`
	Name      string          `json:"name"`
	Type      string          `json:"type"`
	Cron      string          `json:"cron"`
	Status    int             `json:"status"`
	Paused    bool            `json:"paused"`
	ParamsRaw json.RawMessage `json:"params"`
	Params    map[string]interface{}
}

type BasicJob struct {
	*basicJob
}

func (bj *BasicJob) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, &bj.basicJob); err == nil {
		if err = json.Unmarshal(bj.ParamsRaw, &bj.basicJob.Params); err != nil {
			return err
		}
		return nil
	} else {
		return err
	}
}

func (bj BasicJob) GetBasicJob() BasicJob {
	return bj
}

func (c *Client) GetJobs(stackUid string, serverUid *string) ([]Job, error) {
	fmt.Printf("")
	queryStrings := make(map[string]string)
	queryStrings["page"] = "1"
	if serverUid != nil {
		queryStrings["server_uid"] = *serverUid
	}

	var p Pagination
	var result []Job
	var jobRes []*json.RawMessage

	for {
		req, err := c.NewRequest("GET", "/stacks/"+stackUid+"/jobs.json", nil, queryStrings)
		if err != nil {
			return nil, err
		}

		jobRes = nil
		err = c.DoReq(req, &jobRes, &p)
		if err != nil {
			return nil, err
		}

		for _, j := range jobRes {
			var job *Job
			if job, err = JobFactory(*j); err != nil {
				return nil, err
			}
			result = append(result, *job)
		}

		if p.Current < p.Next {
			queryStrings["page"] = strconv.Itoa(p.Next)
		} else {
			break
		}

	}

	return result, nil
}

func (c *Client) GetJob(stackUid string, jobUid string) (*Job, error) {
	req, err := c.NewRequest("GET", "/stacks/"+stackUid+"/jobs/"+jobUid+".json", nil, nil)
	if err != nil {
		return nil, err
	}
	var jobRes *json.RawMessage
	err = c.DoReq(req, &jobRes, nil)
	if err != nil {
		return nil, err
	}
	return JobFactory(*jobRes)
}

func (c *Client) RunJobNow(stackUid string, jobUid string, jobArgs *string) (*AsyncResult, error) {
	var params interface{}
	if jobArgs == nil {
		params = nil
	} else {
		params = struct {
			JobArgs string `json:"job_args"`
		}{
			JobArgs: *jobArgs,
		}
	}
	req, err := c.NewRequest("POST", "/stacks/"+stackUid+"/jobs/"+jobUid+"/run_now.json", params, nil)
	if err != nil {
		return nil, err
	}
	var asyncRes *AsyncResult
	return asyncRes, c.DoReq(req, &asyncRes, nil)
}

// JobCopyResult is the outcome of copying a job. ServerUid and ServerName are empty for a Kubernetes cron job, which runs in
// the target stack's containers. Warning is set when the job was copied but queueing its setup failed; the setup itself runs
// later, so an empty Warning does not mean that the job is installed.
type JobCopyResult struct {
	GenericResponse
	Job        Job    `json:"job"`
	ServerUid  string `json:"server_uid"`
	ServerName string `json:"server_name"`
	Warning    string `json:"warning"`
}

func (r *JobCopyResult) UnmarshalJSON(b []byte) error {
	var raw struct {
		GenericResponse
		Job        json.RawMessage `json:"job"`
		ServerUid  string          `json:"server_uid"`
		ServerName string          `json:"server_name"`
		Warning    string          `json:"warning"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	job, err := JobFactory(raw.Job)
	if err != nil {
		return err
	}
	*r = JobCopyResult{
		GenericResponse: raw.GenericResponse,
		Job:             *job,
		ServerUid:       raw.ServerUid,
		ServerName:      raw.ServerName,
		Warning:         raw.Warning,
	}
	return nil
}

// JobDeleteResult is the outcome of deleting a job. Warning is set when the job was deleted but queueing its cleanup
// failed; the cleanup itself runs later, so an empty Warning does not mean that the job is off its server.
type JobDeleteResult struct {
	GenericResponse
	JobUid  string `json:"job_uid"`
	Warning string `json:"warning"`
}

// CopyJob copies a job to another stack. With a nil serverUid the api picks the server, and refuses when a server job could
// run on several servers of the target stack. The copy of a manually paused job is paused too.
func (c *Client) CopyJob(stackUid string, jobUid string, targetStackUid string, serverUid *string) (*JobCopyResult, error) {
	params := struct {
		TargetStackUid string  `json:"target_stack_id"`
		ServerUid      *string `json:"server_uid,omitempty"`
	}{
		TargetStackUid: targetStackUid,
		ServerUid:      serverUid,
	}
	req, err := c.NewRequest("POST", "/stacks/"+stackUid+"/jobs/"+jobUid+"/copy.json", params, nil)
	if err != nil {
		return nil, err
	}
	var result *JobCopyResult
	if err := c.DoReq(req, &result, nil); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteJob deletes a job. The api removes it from its server or cluster afterwards.
func (c *Client) DeleteJob(stackUid string, jobUid string) (*JobDeleteResult, error) {
	req, err := c.NewRequest("DELETE", "/stacks/"+stackUid+"/jobs/"+jobUid+".json", nil, nil)
	if err != nil {
		return nil, err
	}
	var result *JobDeleteResult
	if err := c.DoReq(req, &result, nil); err != nil {
		return nil, err
	}
	return result, nil
}
