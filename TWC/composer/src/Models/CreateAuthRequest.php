<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class CreateAuthRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'organizationId' => 'organization_id',
        'name' => 'name',
        'idNumber' => 'id_number',
        'legalPerson' => 'legal_person',
        'legalPersonId' => 'legal_person_id',
        'authorizedWay' => 'authorized_way',
        'returnUrl' => 'return_url',
        'userFlowid' => 'user_flowid',
        'srcTenantId' => 'src_tenant_id',
        'srcMerchantId' => 'src_merchant_id',
    ];
    public function validate() {
        Model::validateRequired('name', $this->name, true);
        Model::validateRequired('idNumber', $this->idNumber, true);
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
        if (null !== $this->organizationId) {
            $res['organization_id'] = $this->organizationId;
        }
        if (null !== $this->name) {
            $res['name'] = $this->name;
        }
        if (null !== $this->idNumber) {
            $res['id_number'] = $this->idNumber;
        }
        if (null !== $this->legalPerson) {
            $res['legal_person'] = $this->legalPerson;
        }
        if (null !== $this->legalPersonId) {
            $res['legal_person_id'] = $this->legalPersonId;
        }
        if (null !== $this->authorizedWay) {
            $res['authorized_way'] = $this->authorizedWay;
        }
        if (null !== $this->returnUrl) {
            $res['return_url'] = $this->returnUrl;
        }
        if (null !== $this->userFlowid) {
            $res['user_flowid'] = $this->userFlowid;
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
     * @return CreateAuthRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['organization_id'])){
            $model->organizationId = $map['organization_id'];
        }
        if(isset($map['name'])){
            $model->name = $map['name'];
        }
        if(isset($map['id_number'])){
            $model->idNumber = $map['id_number'];
        }
        if(isset($map['legal_person'])){
            $model->legalPerson = $map['legal_person'];
        }
        if(isset($map['legal_person_id'])){
            $model->legalPersonId = $map['legal_person_id'];
        }
        if(isset($map['authorized_way'])){
            $model->authorizedWay = $map['authorized_way'];
        }
        if(isset($map['return_url'])){
            $model->returnUrl = $map['return_url'];
        }
        if(isset($map['user_flowid'])){
            $model->userFlowid = $map['user_flowid'];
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

    // 机构账号ID，ATO 路径可不传（由来源商户建号解析）
    /**
     * @var string
     */
    public $organizationId;

    // 企业名称
    /**
     * @var string
     */
    public $name;

    // 统一社会信用代码
    /**
     * @var string
     */
    public $idNumber;

    // 法定代表人姓名，RSA解密后明文传入
    /**
     * @var string
     */
    public $legalPerson;

    // 法定代表人证件号，RSA解密后明文传入
    /**
     * @var string
     */
    public $legalPersonId;

    // 授权方式：ONLINE、OFFLINE
    /**
     * @var string
     */
    public $authorizedWay;

    // 签署完成跳转地址，仅 ONLINE 生效
    /**
     * @var string
     */
    public $returnUrl;

    // 经办人实名流程ID，OFFLINE 时必填
    /**
     * @var string
     */
    public $userFlowid;

    // 来源租户ID，ATO 路径必填，TWC 直连留空
    /**
     * @var string
     */
    public $srcTenantId;

    // 来源商户统一社会信用代码，ATO 路径必填，TWC 直连留空
    /**
     * @var string
     */
    public $srcMerchantId;

}
