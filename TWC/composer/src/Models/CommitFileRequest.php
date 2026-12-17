<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class CommitFileRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'authId' => 'auth_id',
        'fileId' => 'file_id',
        'caAgreementFileId' => 'ca_agreement_file_id',
        'srcTenantId' => 'src_tenant_id',
        'srcMerchantId' => 'src_merchant_id',
    ];
    public function validate() {
        Model::validateRequired('authId', $this->authId, true);
        Model::validateRequired('fileId', $this->fileId, true);
    }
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
        if (null !== $this->fileId) {
            $res['file_id'] = $this->fileId;
        }
        if (null !== $this->caAgreementFileId) {
            $res['ca_agreement_file_id'] = $this->caAgreementFileId;
        }
        if (null !== $this->srcTenantId) {
            $res['src_tenant_id'] = $this->srcTenantId;
        }
        if (null !== $this->srcMerchantId) {
            $res['src_merchant_id'] = $this->srcMerchantId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return CommitFileRequest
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
        if(isset($map['file_id'])){
            $model->fileId = $map['file_id'];
        }
        if(isset($map['ca_agreement_file_id'])){
            $model->caAgreementFileId = $map['ca_agreement_file_id'];
        }
        if(isset($map['src_tenant_id'])){
            $model->srcTenantId = $map['src_tenant_id'];
        }
        if(isset($map['src_merchant_id'])){
            $model->srcMerchantId = $map['src_merchant_id'];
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

    // 授权流程ID
    /**
     * @var string
     */
    public $authId;

    // 授权书文件ID
    /**
     * @var string
     */
    public $fileId;

    // 电子认证服务协议文件ID，拆分模式必填
    /**
     * @var string
     */
    public $caAgreementFileId;

    // 来源租户ID，归属校验
    /**
     * @var string
     */
    public $srcTenantId;

    // 来源商户，归属校验
    /**
     * @var string
     */
    public $srcMerchantId;

}
