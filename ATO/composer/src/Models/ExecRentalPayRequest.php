<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class ExecRentalPayRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'orderId' => 'order_id',
        'requestNo' => 'request_no',
        'deductAmount' => 'deduct_amount',
        'deductReason' => 'deduct_reason',
        'deductType' => 'deduct_type',
    ];
    public function validate() {
        Model::validateRequired('orderId', $this->orderId, true);
        Model::validateRequired('requestNo', $this->requestNo, true);
        Model::validateRequired('deductAmount', $this->deductAmount, true);
        Model::validateRequired('deductReason', $this->deductReason, true);
        Model::validateRequired('deductType', $this->deductType, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->orderId) {
            $res['order_id'] = $this->orderId;
        }
        if (null !== $this->requestNo) {
            $res['request_no'] = $this->requestNo;
        }
        if (null !== $this->deductAmount) {
            $res['deduct_amount'] = $this->deductAmount;
        }
        if (null !== $this->deductReason) {
            $res['deduct_reason'] = $this->deductReason;
        }
        if (null !== $this->deductType) {
            $res['deduct_type'] = $this->deductType;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ExecRentalPayRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['order_id'])){
            $model->orderId = $map['order_id'];
        }
        if(isset($map['request_no'])){
            $model->requestNo = $map['request_no'];
        }
        if(isset($map['deduct_amount'])){
            $model->deductAmount = $map['deduct_amount'];
        }
        if(isset($map['deduct_reason'])){
            $model->deductReason = $map['deduct_reason'];
        }
        if(isset($map['deduct_type'])){
            $model->deductType = $map['deduct_type'];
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

    // 订单单号
    /**
     * @var string
     */
    public $orderId;

    // 商家本次扣款请求号
    /**
     * @var string
     */
    public $requestNo;

    // 扣款金额(分)
    /**
     * @var int
     */
    public $deductAmount;

    // 扣款原因
    /**
     * @var string
     */
    public $deductReason;

    // 扣款类型
    // WITHHOLD:代扣
    // PREAUTH:预授权
    /**
     * @var string
     */
    public $deductType;

}
