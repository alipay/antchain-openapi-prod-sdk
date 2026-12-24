<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class CreateSignSchemeRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'orderId' => 'order_id',
        'merchantId' => 'merchant_id',
        'depositType' => 'deposit_type',
        'creditReduceAmount' => 'credit_reduce_amount',
        'preauthAmount' => 'preauth_amount',
        'signedOverdueMinutes' => 'signed_overdue_minutes',
        'scene' => 'scene',
        'contractEnabled' => 'contract_enabled',
    ];
    public function validate() {
        Model::validateRequired('orderId', $this->orderId, true);
        Model::validateRequired('merchantId', $this->merchantId, true);
        Model::validateRequired('depositType', $this->depositType, true);
        Model::validateRequired('signedOverdueMinutes', $this->signedOverdueMinutes, true);
        Model::validateRequired('scene', $this->scene, true);
        Model::validateRequired('contractEnabled', $this->contractEnabled, true);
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
        if (null !== $this->scene) {
            $res['scene'] = $this->scene;
        }
        if (null !== $this->contractEnabled) {
            $res['contract_enabled'] = $this->contractEnabled;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return CreateSignSchemeRequest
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
        if(isset($map['scene'])){
            $model->scene = $map['scene'];
        }
        if(isset($map['contract_enabled'])){
            $model->contractEnabled = $map['contract_enabled'];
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

    // 订单号，须为商户名下短租订单且处于已进件状态（未建单）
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

    // 签约后允许的超期时长（分钟）；签约完成时随订单域 signed 透传，用于订单侧计算关单时间
    /**
     * @var int
     */
    public $signedOverdueMinutes;

    // 签约场景：RENTAL（短租）
    /**
     * @var string
     */
    public $scene;

    // 是否需要合同签署
    /**
     * @var bool
     */
    public $contractEnabled;

}
