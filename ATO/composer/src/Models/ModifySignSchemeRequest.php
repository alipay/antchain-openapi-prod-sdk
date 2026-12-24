<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class ModifySignSchemeRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'orderId' => 'order_id',
        'merchantId' => 'merchant_id',
        'depositType' => 'deposit_type',
        'creditReduceAmount' => 'credit_reduce_amount',
        'preauthAmount' => 'preauth_amount',
        'signedOverdueMinutes' => 'signed_overdue_minutes',
    ];
    public function validate() {
        Model::validateRequired('orderId', $this->orderId, true);
        Model::validateRequired('merchantId', $this->merchantId, true);
        Model::validateRequired('depositType', $this->depositType, true);
        Model::validateRequired('signedOverdueMinutes', $this->signedOverdueMinutes, true);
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
        if (null !== $this->merchantId) {
            $res['merchant_id'] = $this->merchantId;
        }
        if (null !== $this->depositType) {
            $res['deposit_type'] = $this->depositType;
        }
        if (null !== $this->creditReduceAmount) {
            $res['credit_reduce_amount'] = $this->creditReduceAmount;
        }
        if (null !== $this->preauthAmount) {
            $res['preauth_amount'] = $this->preauthAmount;
        }
        if (null !== $this->signedOverdueMinutes) {
            $res['signed_overdue_minutes'] = $this->signedOverdueMinutes;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ModifySignSchemeRequest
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
        if(isset($map['merchant_id'])){
            $model->merchantId = $map['merchant_id'];
        }
        if(isset($map['deposit_type'])){
            $model->depositType = $map['deposit_type'];
        }
        if(isset($map['credit_reduce_amount'])){
            $model->creditReduceAmount = $map['credit_reduce_amount'];
        }
        if(isset($map['preauth_amount'])){
            $model->preauthAmount = $map['preauth_amount'];
        }
        if(isset($map['signed_overdue_minutes'])){
            $model->signedOverdueMinutes = $map['signed_overdue_minutes'];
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

    // 订单号，须为商户名下短租订单，且尚未发起签约
    /**
     * @var string
     */
    public $orderId;

    // 商户社会信用代码
    /**
     * @var string
     */
    public $merchantId;

    // 押金方案
    /**
     * @var string
     */
    public $depositType;

    // 信用减免金额（分）。仅免押=depositAmount，仅预授权=0，免押&预授权 ∈ (0, depositAmount)
    /**
     * @var int
     */
    public $creditReduceAmount;

    // 预授权申请冻结额（分）。仅预授权=depositAmount；免押&预授权满足 0 < preauth_amount ≤ depositAmount；仅免押=0
    /**
     * @var int
     */
    public $preauthAmount;

    // 签约后允许的超期时长（分钟）；建单/修改落库后用于签约完成时 signed 透传
    /**
     * @var int
     */
    public $signedOverdueMinutes;

}
