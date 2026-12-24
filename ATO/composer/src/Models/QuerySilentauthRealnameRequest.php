<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class QuerySilentauthRealnameRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'userFlowId' => 'user_flow_id',
    ];
    public function validate() {
        Model::validateRequired('userFlowId', $this->userFlowId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->userFlowId) {
            $res['user_flow_id'] = $this->userFlowId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QuerySilentauthRealnameRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['user_flow_id'])){
            $model->userFlowId = $map['user_flow_id'];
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

    // 实名认证流程ID（实名认证接口返回值）
    /**
     * @var string
     */
    public $userFlowId;

}
