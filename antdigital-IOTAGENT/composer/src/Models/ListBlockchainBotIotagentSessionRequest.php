<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class ListBlockchainBotIotagentSessionRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'agentId' => 'agent_id',
        'userId' => 'user_id',
        'clientId' => 'client_id',
        'instanceId' => 'instance_id',
        'startTime' => 'start_time',
        'endTime' => 'end_time',
        'pageIndex' => 'page_index',
        'pageSize' => 'page_size',
    ];
    public function validate() {
        Model::validateRequired('pageIndex', $this->pageIndex, true);
        Model::validateRequired('pageSize', $this->pageSize, true);
    }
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
        if (null !== $this->startTime) {
            $res['start_time'] = $this->startTime;
        }
        if (null !== $this->endTime) {
            $res['end_time'] = $this->endTime;
        }
        if (null !== $this->pageIndex) {
            $res['page_index'] = $this->pageIndex;
        }
        if (null !== $this->pageSize) {
            $res['page_size'] = $this->pageSize;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ListBlockchainBotIotagentSessionRequest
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
        if(isset($map['start_time'])){
            $model->startTime = $map['start_time'];
        }
        if(isset($map['end_time'])){
            $model->endTime = $map['end_time'];
        }
        if(isset($map['page_index'])){
            $model->pageIndex = $map['page_index'];
        }
        if(isset($map['page_size'])){
            $model->pageSize = $map['page_size'];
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

    // 智能体ID；设备模式可省略（改传 client_id）；存量模式保留（I-0152）
    /**
     * @var string
     */
    public $agentId;

    // 用户ID；仅作可选过滤，不作为授权依据（I-0152）
    /**
     * @var string
     */
    public $userId;

    // 设备标识（如 MAC/IMEI）；设备维度查会话列表（I-0152）：返回该设备绑定的会话，不因改绑把历史归到新 Agent
    /**
     * @var string
     */
    public $clientId;

    // 实例ID；设备模式可省略；存量模式保留（I-0152）
    /**
     * @var string
     */
    public $instanceId;

    // 会话更新时间筛选区间起点（毫秒时间戳，闭区间）；上游按日期加载时传当天 00:00:00.000；与 end_time 可只传其一，不传则该侧不限
    /**
     * @var int
     */
    public $startTime;

    // 会话更新时间筛选区间终点（毫秒时间戳，闭区间）；上游按日期加载时传当天 23:59:59.999；与 start_time 可只传其一，不传则该侧不限
    /**
     * @var int
     */
    public $endTime;

    // 当前页
    /**
     * @var int
     */
    public $pageIndex;

    // 页面大小
    /**
     * @var int
     */
    public $pageSize;

}
