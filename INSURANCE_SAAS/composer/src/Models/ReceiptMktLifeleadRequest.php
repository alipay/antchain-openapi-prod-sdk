<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\INSURANCE_SAAS\Models;

use AlibabaCloud\Tea\Model;

class ReceiptMktLifeleadRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'requestId' => 'request_id',
        'projectId' => 'project_id',
        'registerRequestId' => 'register_request_id',
        'leadId' => 'lead_id',
        'taskId' => 'task_id',
        'outSerialNo' => 'out_serial_no',
        'messageDetail' => 'message_detail',
        'extInfo' => 'ext_info',
    ];
    public function validate() {
        Model::validateRequired('requestId', $this->requestId, true);
        Model::validateRequired('projectId', $this->projectId, true);
        Model::validateRequired('registerRequestId', $this->registerRequestId, true);
        Model::validateRequired('leadId', $this->leadId, true);
        Model::validateRequired('taskId', $this->taskId, true);
        Model::validateRequired('messageDetail', $this->messageDetail, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->requestId) {
            $res['request_id'] = $this->requestId;
        }
        if (null !== $this->projectId) {
            $res['project_id'] = $this->projectId;
        }
        if (null !== $this->registerRequestId) {
            $res['register_request_id'] = $this->registerRequestId;
        }
        if (null !== $this->leadId) {
            $res['lead_id'] = $this->leadId;
        }
        if (null !== $this->taskId) {
            $res['task_id'] = $this->taskId;
        }
        if (null !== $this->outSerialNo) {
            $res['out_serial_no'] = $this->outSerialNo;
        }
        if (null !== $this->messageDetail) {
            $res['message_detail'] = $this->messageDetail;
        }
        if (null !== $this->extInfo) {
            $res['ext_info'] = $this->extInfo;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ReceiptMktLifeleadRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['request_id'])){
            $model->requestId = $map['request_id'];
        }
        if(isset($map['project_id'])){
            $model->projectId = $map['project_id'];
        }
        if(isset($map['register_request_id'])){
            $model->registerRequestId = $map['register_request_id'];
        }
        if(isset($map['lead_id'])){
            $model->leadId = $map['lead_id'];
        }
        if(isset($map['task_id'])){
            $model->taskId = $map['task_id'];
        }
        if(isset($map['out_serial_no'])){
            $model->outSerialNo = $map['out_serial_no'];
        }
        if(isset($map['message_detail'])){
            $model->messageDetail = $map['message_detail'];
        }
        if(isset($map['ext_info'])){
            $model->extInfo = $map['ext_info'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    // 回执请求ID
    /**
     * @var string
     */
    public $requestId;

    // 保险营销项目ID
    /**
     * @var string
     */
    public $projectId;

    // 线索接收请求时的请求id，用于命中线索批次
    /**
     * @var string
     */
    public $registerRequestId;

    // 统一线索ID，须与该批次通知时一致
    /**
     * @var string
     */
    public $leadId;

    // 外呼任务ID，蚂蚁据此映射加V链路
    /**
     * @var string
     */
    public $taskId;

    // 服务商外呼流水号
    /**
     * @var string
     */
    public $outSerialNo;

    // 外呼回执明细的 JSON 字符串
    /**
     * @var string
     */
    public $messageDetail;

    // 扩展字段（JSON 字符串）
    /**
     * @var string
     */
    public $extInfo;

}
