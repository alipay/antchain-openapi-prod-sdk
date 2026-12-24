<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class QuerySilentauthAuthRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'authId' => 'auth_id',
        'merchantId' => 'merchant_id',
        'merchantName' => 'merchant_name',
        'merchantLegalName' => 'merchant_legal_name',
        'merchantLegalIdNumber' => 'merchant_legal_id_number',
    ];
    public function validate() {}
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
        return $res;
    }
    /**
     * @param array $map
     * @return QuerySilentauthAuthRequest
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

    // 授权流程ID（auth.create 的返回值）
    /**
     * @var string
     */
    public $authId;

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

}
