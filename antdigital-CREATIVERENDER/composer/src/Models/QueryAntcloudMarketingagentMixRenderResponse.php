<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

use AntChain\CREATIVERENDER\Models\VideoOutput;
use AntChain\CREATIVERENDER\Models\FailedScript;

class QueryAntcloudMarketingagentMixRenderResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'taskId' => 'task_id',
        'status' => 'status',
        'outputs' => 'outputs',
        'failedScripts' => 'failed_scripts',
        'generatedCount' => 'generated_count',
        'currentCredit' => 'current_credit',
        'errorMessage' => 'error_message',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->reqMsgId) {
            $res['req_msg_id'] = $this->reqMsgId;
        }
        if (null !== $this->resultCode) {
            $res['result_code'] = $this->resultCode;
        }
        if (null !== $this->resultMsg) {
            $res['result_msg'] = $this->resultMsg;
        }
        if (null !== $this->taskId) {
            $res['task_id'] = $this->taskId;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->outputs) {
            $res['outputs'] = [];
            if(null !== $this->outputs && is_array($this->outputs)){
                $n = 0;
                foreach($this->outputs as $item){
                    $res['outputs'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        if (null !== $this->failedScripts) {
            $res['failed_scripts'] = [];
            if(null !== $this->failedScripts && is_array($this->failedScripts)){
                $n = 0;
                foreach($this->failedScripts as $item){
                    $res['failed_scripts'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        if (null !== $this->generatedCount) {
            $res['generated_count'] = $this->generatedCount;
        }
        if (null !== $this->currentCredit) {
            $res['current_credit'] = $this->currentCredit;
        }
        if (null !== $this->errorMessage) {
            $res['error_message'] = $this->errorMessage;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryAntcloudMarketingagentMixRenderResponse
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['req_msg_id'])){
            $model->reqMsgId = $map['req_msg_id'];
        }
        if(isset($map['result_code'])){
            $model->resultCode = $map['result_code'];
        }
        if(isset($map['result_msg'])){
            $model->resultMsg = $map['result_msg'];
        }
        if(isset($map['task_id'])){
            $model->taskId = $map['task_id'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['outputs'])){
            if(!empty($map['outputs'])){
                $model->outputs = [];
                $n = 0;
                foreach($map['outputs'] as $item) {
                    $model->outputs[$n++] = null !== $item ? VideoOutput::fromMap($item) : $item;
                }
            }
        }
        if(isset($map['failed_scripts'])){
            if(!empty($map['failed_scripts'])){
                $model->failedScripts = [];
                $n = 0;
                foreach($map['failed_scripts'] as $item) {
                    $model->failedScripts[$n++] = null !== $item ? FailedScript::fromMap($item) : $item;
                }
            }
        }
        if(isset($map['generated_count'])){
            $model->generatedCount = $map['generated_count'];
        }
        if(isset($map['current_credit'])){
            $model->currentCredit = $map['current_credit'];
        }
        if(isset($map['error_message'])){
            $model->errorMessage = $map['error_message'];
        }
        return $model;
    }
    // 请求唯一ID，用于链路跟踪和问题排查
    /**
     * @var string
     */
    public $reqMsgId;

    // 结果码，一般OK表示调用成功
    /**
     * @var string
     */
    public $resultCode;

    // 异常信息的文本描述
    /**
     * @var string
     */
    public $resultMsg;

    // 渲染任务 ID
    /**
     * @var string
     */
    public $taskId;

    // PROCESSING / COMPLETED / FAILED / SUBMIT_UNKNOWN
    /**
     * @var string
     */
    public $status;

    // 成功生成的成片列表，按脚本序号升序返回
    /**
     * @var VideoOutput[]
     */
    public $outputs;

    // 未生成成片的脚本列表
    /**
     * @var FailedScript[]
     */
    public $failedScripts;

    // 成功生成视频条数
    /**
     * @var int
     */
    public $generatedCount;

    // 仅本次渲染阶段费用，整数；向上取整，未知时不返回
    /**
     * @var int
     */
    public $currentCredit;

    // FAILED 或 SUBMIT_UNKNOWN 时的脱敏失败原因
    /**
     * @var string
     */
    public $errorMessage;

}
