<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\MEDISAAS\Models;

use AlibabaCloud\Tea\Model;
use GuzzleHttp\Psr7\Stream;

class QueryAntdigitalIntellidoctorKnowledgeOcrRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'fileId' => 'file_id',
        'userId' => 'user_id',
        'sessionId' => 'session_id',
        'msgId' => 'msg_id',
        'query' => 'query',
        'customCode' => 'custom_code',
        'deviceId' => 'device_id',
        'fileType' => 'file_type',
    ];
    public function validate() {
        Model::validateRequired('fileId', $this->fileId, true);
        Model::validateRequired('sessionId', $this->sessionId, true);
        Model::validateRequired('msgId', $this->msgId, true);
        Model::validateRequired('customCode', $this->customCode, true);
        Model::validateRequired('fileType', $this->fileType, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->fileObject) {
            $res['fileObject'] = $this->fileObject;
        }
        if (null !== $this->fileObjectName) {
            $res['fileObjectName'] = $this->fileObjectName;
        }
        if (null !== $this->fileId) {
            $res['file_id'] = $this->fileId;
        }
        if (null !== $this->userId) {
            $res['user_id'] = $this->userId;
        }
        if (null !== $this->sessionId) {
            $res['session_id'] = $this->sessionId;
        }
        if (null !== $this->msgId) {
            $res['msg_id'] = $this->msgId;
        }
        if (null !== $this->query) {
            $res['query'] = $this->query;
        }
        if (null !== $this->customCode) {
            $res['custom_code'] = $this->customCode;
        }
        if (null !== $this->deviceId) {
            $res['device_id'] = $this->deviceId;
        }
        if (null !== $this->fileType) {
            $res['file_type'] = $this->fileType;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryAntdigitalIntellidoctorKnowledgeOcrRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['fileObject'])){
            $model->fileObject = $map['fileObject'];
        }
        if(isset($map['fileObjectName'])){
            $model->fileObjectName = $map['fileObjectName'];
        }
        if(isset($map['file_id'])){
            $model->fileId = $map['file_id'];
        }
        if(isset($map['user_id'])){
            $model->userId = $map['user_id'];
        }
        if(isset($map['session_id'])){
            $model->sessionId = $map['session_id'];
        }
        if(isset($map['msg_id'])){
            $model->msgId = $map['msg_id'];
        }
        if(isset($map['query'])){
            $model->query = $map['query'];
        }
        if(isset($map['custom_code'])){
            $model->customCode = $map['custom_code'];
        }
        if(isset($map['device_id'])){
            $model->deviceId = $map['device_id'];
        }
        if(isset($map['file_type'])){
            $model->fileType = $map['file_type'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    /**
     * @var string
     */
    public $productInstanceId;

    // 文件id，多文件以,分割
    /**
     * @description 待上传文件
     * @var Stream
     */
    public $fileObject;

    /**
     * @description 待上传文件名
     * @var string
     */
    public $fileObjectName;

    /**
     * @var string
     */
    public $fileId;

    // 用户id
    /**
     * @var string
     */
    public $userId;

    // 会话id
    /**
     * @var string
     */
    public $sessionId;

    // 当前轮次消息id
    /**
     * @var string
     */
    public $msgId;

    // 问题
    /**
     * @var string
     */
    public $query;

    // 客户侧租户Code
    /**
     * @var string
     */
    public $customCode;

    // 设备ID
    /**
     * @var string
     */
    public $deviceId;

    // 文件类型，对应服务场景
    /**
     * @var string
     */
    public $fileType;

}
