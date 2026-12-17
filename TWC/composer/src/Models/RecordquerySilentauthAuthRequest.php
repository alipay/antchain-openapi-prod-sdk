<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class RecordquerySilentauthAuthRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'name' => 'name',
        'idNumber' => 'id_number',
        'legalPerson' => 'legal_person',
        'legalPersonId' => 'legal_person_id',
        'organizationId' => 'organization_id',
        'authId' => 'auth_id',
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
        if (null !== $this->organizationId) {
            $res['organization_id'] = $this->organizationId;
        }
        if (null !== $this->authId) {
            $res['auth_id'] = $this->authId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return RecordquerySilentauthAuthRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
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
        if(isset($map['organization_id'])){
            $model->organizationId = $map['organization_id'];
        }
        if(isset($map['auth_id'])){
            $model->authId = $map['auth_id'];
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

    // 法定代表人姓名（ATO已解密明文传入）
    /**
     * @var string
     */
    public $legalPerson;

    // 法定代表人证件号（ATO已解密明文传入）
    /**
     * @var string
     */
    public $legalPersonId;

    // 企业账号，twc直连商户必传
    /**
     * @var string
     */
    public $organizationId;

    // 授权id
    /**
     * @var string
     */
    public $authId;

}
