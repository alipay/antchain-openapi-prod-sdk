<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class CreateBlockchainBotIotagentSessionRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'agentId' => 'agent_id',
        'userId' => 'user_id',
        'clientId' => 'client_id',
        'instanceId' => 'instance_id',
        'clientType' => 'client_type',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->agentId) {
            $res['agent_id'] = $this->agentId;
        }
        if (null !== $this->userId) {
            $res['user_id'] = $this->userId;
        }
        if (null !== $this->clientId) {
            $res['client_id'] = $this->clientId;
        }
        if (null !== $this->instanceId) {
            $res['instance_id'] = $this->instanceId;
        }
        if (null !== $this->clientType) {
            $res['client_type'] = $this->clientType;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return CreateBlockchainBotIotagentSessionRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['agent_id'])){
            $model->agentId = $map['agent_id'];
        }
        if(isset($map['user_id'])){
            $model->userId = $map['user_id'];
        }
        if(isset($map['client_id'])){
            $model->clientId = $map['client_id'];
        }
        if(isset($map['instance_id'])){
            $model->instanceId = $map['instance_id'];
        }
        if(isset($map['client_type'])){
            $model->clientType = $map['client_type'];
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

    // 智能体ID；设备模式可省略，由 client_id 权威绑定解析唯一 Agent；存量模式保留必传；显式传入须与解析结果一致（I-0152）
    /**
     * @var string
     */
    public $agentId;

    // 用户ID；可省略；设备模式未传时由服务端分配会话级匿名身份并保存；后续从 Session 继承（I-0152）
    /**
     * @var string
     */
    public $userId;

    // 设备标识（如 MAC/IMEI）；设备模式主入口：按权威绑定解析 Agent/业务实例；存量模式为可选绑定校验（I-0152）
    /**
     * @var string
     */
    public $clientId;

    // 实例ID；设备绑定归属唯一时可省略，歧义时须补传；显式传入须与归属一致否则拒绝（I-0152）
    /**
     * @var string
     */
    public $instanceId;

    // 客户端类型，可选；支持 DEFAULT_IOA_API（默认）、MOBILE_IOA_API（移动端 H5/App）、WEB_IOA_API（PC 网页端），不传默认走 DEFAULT_IOA_API
    /**
     * @var string
     */
    public $clientType;

}
