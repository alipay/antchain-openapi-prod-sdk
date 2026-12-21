<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

use AntChain\CREATIVERENDER\Models\MediaReport;
use AntChain\CREATIVERENDER\Models\MixScript;

class QueryAntcloudMarketingagentMixScriptResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'taskId' => 'task_id',
        'status' => 'status',
        'scriptVersion' => 'script_version',
        'videoCount' => 'video_count',
        'mediaReport' => 'media_report',
        'scripts' => 'scripts',
        'analysisDetail' => 'analysis_detail',
        'originalStoryboards' => 'original_storyboards',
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
        if (null !== $this->scriptVersion) {
            $res['script_version'] = $this->scriptVersion;
        }
        if (null !== $this->videoCount) {
            $res['video_count'] = $this->videoCount;
        }
        if (null !== $this->mediaReport) {
            $res['media_report'] = null !== $this->mediaReport ? $this->mediaReport->toMap() : null;
        }
        if (null !== $this->scripts) {
            $res['scripts'] = [];
            if(null !== $this->scripts && is_array($this->scripts)){
                $n = 0;
                foreach($this->scripts as $item){
                    $res['scripts'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        if (null !== $this->analysisDetail) {
            $res['analysis_detail'] = $this->analysisDetail;
        }
        if (null !== $this->originalStoryboards) {
            $res['original_storyboards'] = $this->originalStoryboards;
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
     * @return QueryAntcloudMarketingagentMixScriptResponse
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
        if(isset($map['script_version'])){
            $model->scriptVersion = $map['script_version'];
        }
        if(isset($map['video_count'])){
            $model->videoCount = $map['video_count'];
        }
        if(isset($map['media_report'])){
            $model->mediaReport = MediaReport::fromMap($map['media_report']);
        }
        if(isset($map['scripts'])){
            if(!empty($map['scripts'])){
                $model->scripts = [];
                $n = 0;
                foreach($map['scripts'] as $item) {
                    $model->scripts[$n++] = null !== $item ? MixScript::fromMap($item) : $item;
                }
            }
        }
        if(isset($map['analysis_detail'])){
            $model->analysisDetail = $map['analysis_detail'];
        }
        if(isset($map['original_storyboards'])){
            $model->originalStoryboards = $map['original_storyboards'];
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

    // 脚本任务 ID
    /**
     * @var string
     */
    public $taskId;

    // PROCESSING / COMPLETED / FAILED / SUBMIT_UNKNOWN
    /**
     * @var string
     */
    public $status;

    // 脚本版本；首次为 1，每次重生成加 1
    /**
     * @var int
     */
    public $scriptVersion;

    // 本次任务生成脚本条数
    /**
     * @var int
     */
    public $videoCount;

    // 素材解析汇总
    /**
     * @var MediaReport
     */
    public $mediaReport;

    // 混剪脚本列表
    /**
     * @var MixScript[]
     */
    public $scripts;

    // 复刻场景的参考视频拆解详情；THEME 为空或不返回
    /**
     * @var string
     */
    public $analysisDetail;

    // 复刻场景的原片逐镜拆解；THEME 为空或不返回
    /**
     * @var string
     */
    public $originalStoryboards;

    // 本次脚本阶段费用，整数；向上取整，未知时不返回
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
