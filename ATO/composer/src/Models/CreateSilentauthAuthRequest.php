<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class CreateSilentauthAuthRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'merchantId' => 'merchant_id',
        'merchantName' => 'merchant_name',
        'merchantLegalName' => 'merchant_legal_name',
        'merchantLegalIdNumber' => 'merchant_legal_id_number',
        'authorizedWay' => 'authorized_way',
        'returnUrl' => 'return_url',
        'userFlowId' => 'user_flow_id',
        'mobile' => 'mobile',
    ];
    public function validate() {
        Model::validateRequired('merchantId', $this->merchantId, true);
        Model::validateRequired('merchantName', $this->merchantName, true);
        Model::validateRequired('merchantLegalName', $this->merchantLegalName, true);
        Model::validateRequired('merchantLegalIdNumber', $this->merchantLegalIdNumber, true);
        Model::validateRequired('authorizedWay', $this->authorizedWay, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->merchantId) {
            $res['merchant_id'] = $this->merchantId;
        }
        if (null !== $this->merchantName) {
            $res['merchant_name'] = $this->merchantName;
        }
        if (null !== $this->merchantLegalName) {
            $res['merchant_legal_name'] = $this->merchantLegalName;
        }
        if (null !== $this->merchantLegalIdNumber) {
            $res['merchant_legal_id_number'] = $this->merchantLegalIdNumber;
        }
        if (null !== $this->authorizedWay) {
            $res['authorized_way'] = $this->authorizedWay;
        }
        if (null !== $this->returnUrl) {
            $res['return_url'] = $this->returnUrl;
        }
        if (null !== $this->userFlowId) {
            $res['user_flow_id'] = $this->userFlowId;
        }
        if (null !== $this->mobile) {
            $res['mobile'] = $this->mobile;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return CreateSilentauthAuthRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['merchant_id'])){
            $model->merchantId = $map['merchant_id'];
        }
        if(isset($map['merchant_name'])){
            $model->merchantName = $map['merchant_name'];
        }
        if(isset($map['merchant_legal_name'])){
            $model->merchantLegalName = $map['merchant_legal_name'];
        }
        if(isset($map['merchant_legal_id_number'])){
            $model->merchantLegalIdNumber = $map['merchant_legal_id_number'];
        }
        if(isset($map['authorized_way'])){
            $model->authorizedWay = $map['authorized_way'];
        }
        if(isset($map['return_url'])){
            $model->returnUrl = $map['return_url'];
        }
        if(isset($map['user_flow_id'])){
            $model->userFlowId = $map['user_flow_id'];
        }
        if(isset($map['mobile'])){
            $model->mobile = $map['mobile'];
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

    // 企业统一社会信用代码
    /**
     * @var string
     */
    public $merchantId;

    // 企业名称，须与工商登记一致
    /**
     * @var string
     */
    public $merchantName;

    // 法定代表人姓名，RSA公钥加密传输
    /**
     * @var string
     */
    public $merchantLegalName;

    // 法定代表人证件号，RSA公钥加密传输
    /**
     * @var string
     */
    public $merchantLegalIdNumber;

    // 授权方式：ONLINE线上电子签署、OFFLINE线下盖章回传
    /**
     * @var string
     */
    public $authorizedWay;

    // 签署完成后的跳转地址，仅ONLINE生效
    /**
     * @var string
     */
    public $returnUrl;

    // 法人实名认证流程ID，OFFLINE必填
    /**
     * @var string
     */
    public $userFlowId;

    // 法人手机号 首次调用接口必传
    /**
     * @var string
     */
    public $mobile;

}
