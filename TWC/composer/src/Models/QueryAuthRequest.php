<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class QueryAuthRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'authId' => 'auth_id',
        'organizationId' => 'organization_id',
        'name' => 'name',
        'idNumber' => 'id_number',
        'legalPerson' => 'legal_person',
        'legalPersonId' => 'legal_person_id',
        'srcTenantId' => 'src_tenant_id',
        'srcMerchantId' => 'src_merchant_id',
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
     * @return QueryAuthRequest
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

    // 机构账号ID，auth_id 为空时必传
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

    // 法定代表人姓名
    /**
     * @var string
     */
    public $legalPerson;

    // 法定代表人证件号
    /**
     * @var string
     */
    public $legalPersonId;

    // 来源租户ID，ATO 路径必填
    /**
     * @var string
     */
    public $srcTenantId;

    // 来源商户统一社会信用代码，ATO 路径必填
    /**
     * @var string
     */
    public $srcMerchantId;

}
