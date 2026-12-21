<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CLIPRODUCT\Models;

use AlibabaCloud\Tea\Model;

class CreateBusinessOrdervRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'orderId' => 'order_id',
        'orderName' => 'order_name',
        'orderAmount' => 'order_amount',
        'orderNamez' => 'order_namez',
    ];
    public function validate() {
        Model::validateRequired('orderId', $this->orderId, true);
        Model::validateRequired('orderName', $this->orderName, true);
        Model::validateRequired('orderNamez', $this->orderNamez, true);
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
        if (null !== $this->orderName) {
            $res['order_name'] = $this->orderName;
        }
        if (null !== $this->orderAmount) {
            $res['order_amount'] = $this->orderAmount;
        }
        if (null !== $this->orderNamez) {
            $res['order_namez'] = $this->orderNamez;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return CreateBusinessOrdervRequest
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
        if(isset($map['order_name'])){
            $model->orderName = $map['order_name'];
        }
        if(isset($map['order_amount'])){
            $model->orderAmount = $map['order_amount'];
        }
        if(isset($map['order_namez'])){
            $model->orderNamez = $map['order_namez'];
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

    // 订单编号
    /**
     * @var string
     */
    public $orderId;

    // 订单名称
    /**
     * @var string
     */
    public $orderName;

    // 订单金额
    /**
     * @var int
     */
    public $orderAmount;

    // 订单名称
    /**
     * @var string
     */
    public $orderNamez;

}
