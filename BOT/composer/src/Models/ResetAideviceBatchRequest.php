<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\BOT\Models;

use AlibabaCloud\Tea\Model;

class ResetAideviceBatchRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'deviceIds' => 'device_ids',
        'resetType' => 'reset_type',
    ];
    public function validate() {
        Model::validateRequired('deviceIds', $this->deviceIds, true);
        Model::validateRequired('resetType', $this->resetType, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->deviceIds) {
            $res['device_ids'] = $this->deviceIds;
        }
        if (null !== $this->resetType) {
            $res['reset_type'] = $this->resetType;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ResetAideviceBatchRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['device_ids'])){
            if(!empty($map['device_ids'])){
                $model->deviceIds = $map['device_ids'];
            }
        }
        if(isset($map['reset_type'])){
            $model->resetType = $map['reset_type'];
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

    // 需要重置的设备Id集合
    /**
     * @var string[]
     */
    public $deviceIds;

    // 重置类型：CLOUD_ONLY / CLOUD_AND_HARDWARE
    /**
     * @var string
     */
    public $resetType;

}
