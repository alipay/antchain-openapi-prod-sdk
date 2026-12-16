<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\GESAAS_SPI\Models;

use AlibabaCloud\Tea\Model;

use AntChain\GESAAS_SPI\Models\ParkingOrderStatusInfo;

class SyncOmngParkingstatusRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'requestId' => 'request_id',
        'orderList' => 'order_list',
    ];
    public function validate() {
        Model::validateRequired('requestId', $this->requestId, true);
        Model::validateRequired('orderList', $this->orderList, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->requestId) {
            $res['request_id'] = $this->requestId;
        }
        if (null !== $this->orderList) {
            $res['order_list'] = [];
            if(null !== $this->orderList && is_array($this->orderList)){
                $n = 0;
                foreach($this->orderList as $item){
                    $res['order_list'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        return $res;
    }
    /**
     * @param array $map
     * @return SyncOmngParkingstatusRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['request_id'])){
            $model->requestId = $map['request_id'];
        }
        if(isset($map['order_list'])){
            if(!empty($map['order_list'])){
                $model->orderList = [];
                $n = 0;
                foreach($map['order_list'] as $item) {
                    $model->orderList[$n++] = null !== $item ? ParkingOrderStatusInfo::fromMap($item) : $item;
                }
            }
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

    // 请求ID
    /**
     * @var string
     */
    public $requestId;

    // 停车缴费订单状态信息
    /**
     * @var ParkingOrderStatusInfo[]
     */
    public $orderList;

}
