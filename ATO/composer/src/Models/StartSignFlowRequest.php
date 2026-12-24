<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

use AntChain\ATO\Models\ContractSignContext;

class StartSignFlowRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'orderId' => 'order_id',
        'merchantId' => 'merchant_id',
        'returnUrl' => 'return_url',
        'contractSignContext' => 'contract_sign_context',
    ];
    public function validate() {
        Model::validateRequired('orderId', $this->orderId, true);
        Model::validateRequired('merchantId', $this->merchantId, true);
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
        if (null !== $this->returnUrl) {
            $res['return_url'] = $this->returnUrl;
        }
        if (null !== $this->contractSignContext) {
            $res['contract_sign_context'] = null !== $this->contractSignContext ? $this->contractSignContext->toMap() : null;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return StartSignFlowRequest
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
        if(isset($map['return_url'])){
            $model->returnUrl = $map['return_url'];
        }
        if(isset($map['contract_sign_context'])){
            $model->contractSignContext = ContractSignContext::fromMap($map['contract_sign_context']);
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

    // 订单号，须为商户名下短租订单且已建签约单
    /**
     * @var string
     */
    public $orderId;

    // 91XXXXXXXXXXXXXXXX9W
    /**
     * @var string
     */
    public $merchantId;

    // 签约回调地址
    /**
     * @var string
     */
    public $returnUrl;

    // 合同签署上下文
    /**
     * @var ContractSignContext
     */
    public $contractSignContext;

}
