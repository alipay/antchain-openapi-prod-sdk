<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class QueryRentalPayRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'orderId' => 'order_id',
        'requestNo' => 'request_no',
        'deductType' => 'deduct_type',
    ];
    public function validate() {
        Model::validateRequired('orderId', $this->orderId, true);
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
        if (null !== $this->deductType) {
            $res['deduct_type'] = $this->deductType;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryRentalPayRequest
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

    // 商家本次扣款请求号,用于定位指令
    // 如果传递返回最新的
    /**
     * @var string
     */
    public $requestNo;

    // 扣款类型 WITHHOLD:代扣 PREAUTH:预授权
    /**
     * @var string
     */
    public $deductType;

}
