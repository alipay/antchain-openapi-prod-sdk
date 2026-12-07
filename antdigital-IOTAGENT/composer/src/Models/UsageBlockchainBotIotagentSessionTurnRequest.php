<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class UsageBlockchainBotIotagentSessionTurnRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'agentId' => 'agent_id',
        'sessionId' => 'session_id',
        'turnId' => 'turn_id',
    ];
    public function validate() {
        Model::validateRequired('sessionId', $this->sessionId, true);
        Model::validateRequired('turnId', $this->turnId, true);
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
        if (null !== $this->sessionId) {
            $res['session_id'] = $this->sessionId;
        }
        if (null !== $this->turnId) {
            $res['turn_id'] = $this->turnId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return UsageBlockchainBotIotagentSessionTurnRequest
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
        if(isset($map['session_id'])){
            $model->sessionId = $map['session_id'];
        }
        if(isset($map['turn_id'])){
            $model->turnId = $map['turn_id'];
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

    // 智能体ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝
    /**
     * @var string
     */
    public $agentId;

    // 会话ID
    /**
     * @var string
     */
    public $sessionId;

    // 轮次ID（Chat 收流帧顶层 turnId）
    /**
     * @var string
     */
    public $turnId;

}
