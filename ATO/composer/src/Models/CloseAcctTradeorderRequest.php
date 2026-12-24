<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class CloseAcctTradeorderRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'platformId' => 'platform_id',
        'orderId' => 'order_id',
        'acctTradeOrderId' => 'acct_trade_order_id',
        'closeReason' => 'close_reason',
        'closeDesc' => 'close_desc',
    ];
    public function validate() {
        Model::validateRequired('platformId', $this->platformId, true);
        Model::validateRequired('orderId', $this->orderId, true);
        Model::validateRequired('acctTradeOrderId', $this->acctTradeOrderId, true);
        Model::validateRequired('closeReason', $this->closeReason, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->platformId) {
            $res['platform_id'] = $this->platformId;
        }
        if (null !== $this->orderId) {
            $res['order_id'] = $this->orderId;
        }
        if (null !== $this->acctTradeOrderId) {
            $res['acct_trade_order_id'] = $this->acctTradeOrderId;
        }
        if (null !== $this->closeReason) {
            $res['close_reason'] = $this->closeReason;
        }
        if (null !== $this->closeDesc) {
            $res['close_desc'] = $this->closeDesc;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return CloseAcctTradeorderRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['platform_id'])){
            $model->platformId = $map['platform_id'];
        }
        if(isset($map['order_id'])){
            $model->orderId = $map['order_id'];
        }
        if(isset($map['acct_trade_order_id'])){
            $model->acctTradeOrderId = $map['acct_trade_order_id'];
        }
        if(isset($map['close_reason'])){
            $model->closeReason = $map['close_reason'];
        }
        if(isset($map['close_desc'])){
            $model->closeDesc = $map['close_desc'];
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

    // 平台的统一社会信用代码，长度大于0小于等于200
    /**
     * @var string
     */
    public $platformId;

    // 签约单号，长度不可超过50
    /**
     * @var string
     */
    public $orderId;

    // 交易订单号，长度大于6小于50
    /**
     * @var string
     */
    public $acctTradeOrderId;

    // 关闭原因：PENALTY_PAID_OTHER（违约款已通过其他途径支付）、PLATFORM_TERMINATE（平台终止）
    /**
     * @var string
     */
    public $closeReason;

    // 关闭描述，长度小于等于64
    /**
     * @var string
     */
    public $closeDesc;

}
