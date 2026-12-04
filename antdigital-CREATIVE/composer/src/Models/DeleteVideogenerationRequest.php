<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVE\Models;

use AlibabaCloud\Tea\Model;

class DeleteVideogenerationRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'providerTaskId' => 'provider_task_id',
    ];
    public function validate() {
        Model::validateRequired('providerTaskId', $this->providerTaskId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->providerTaskId) {
            $res['provider_task_id'] = $this->providerTaskId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return DeleteVideogenerationRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['provider_task_id'])){
            $model->providerTaskId = $map['provider_task_id'];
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

    // 供应商任务id
    /**
     * @var string
     */
    public $providerTaskId;

}
