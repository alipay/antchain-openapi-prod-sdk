<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class NotifySilentauthResultRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'authId' => 'auth_id',
        'status' => 'status',
        'failReason' => 'fail_reason',
        'validStartTime' => 'valid_start_time',
        'validEndTime' => 'valid_end_time',
    ];
    public function validate() {
        Model::validateRequired('authId', $this->authId, true);
        Model::validateRequired('status', $this->status, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->authId) {
            $res['auth_id'] = $this->authId;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->failReason) {
            $res['fail_reason'] = $this->failReason;
        }
        if (null !== $this->validStartTime) {
            $res['valid_start_time'] = $this->validStartTime;
        }
        if (null !== $this->validEndTime) {
            $res['valid_end_time'] = $this->validEndTime;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return NotifySilentauthResultRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['auth_id'])){
            $model->authId = $map['auth_id'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['fail_reason'])){
            $model->failReason = $map['fail_reason'];
        }
        if(isset($map['valid_start_time'])){
            $model->validStartTime = $map['valid_start_time'];
        }
        if(isset($map['valid_end_time'])){
            $model->validEndTime = $map['valid_end_time'];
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

    // 授权流程ID
    /**
     * @var string
     */
    public $authId;

    // 授权状态：1 进行中、2 授权成功、3 授权失败、4 取消授权
    /**
     * @var string
     */
    public $status;

    // 授权失败原因，status 为 3 时返回
    /**
     * @var string
     */
    public $failReason;

    // 授权生效时间，格式 yyyyMMdd
    /**
     * @var string
     */
    public $validStartTime;

    // 授权失效时间，格式 yyyyMMdd
    /**
     * @var string
     */
    public $validEndTime;

}
