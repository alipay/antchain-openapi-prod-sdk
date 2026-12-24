<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class ContractSignThirdSignerModel extends Model {
    protected $_name = [
        'tag' => 'tag',
        'signOrder' => 'sign_order',
        'orgName' => 'org_name',
        'orgIdType' => 'org_id_type',
        'orgIdNumber' => 'org_id_number',
        'orgLegalName' => 'org_legal_name',
        'orgLegalIdNumber' => 'org_legal_id_number',
        'sealId' => 'seal_id',
    ];
    public function validate() {
        Model::validateRequired('tag', $this->tag, true);
        Model::validateRequired('orgName', $this->orgName, true);
        Model::validateRequired('orgIdType', $this->orgIdType, true);
        Model::validateRequired('orgIdNumber', $this->orgIdNumber, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->tag) {
            $res['tag'] = $this->tag;
        }
        if (null !== $this->signOrder) {
            $res['sign_order'] = $this->signOrder;
        }
        if (null !== $this->orgName) {
            $res['org_name'] = $this->orgName;
        }
        if (null !== $this->orgIdType) {
            $res['org_id_type'] = $this->orgIdType;
        }
        if (null !== $this->orgIdNumber) {
            $res['org_id_number'] = $this->orgIdNumber;
        }
        if (null !== $this->orgLegalName) {
            $res['org_legal_name'] = $this->orgLegalName;
        }
        if (null !== $this->orgLegalIdNumber) {
            $res['org_legal_id_number'] = $this->orgLegalIdNumber;
        }
        if (null !== $this->sealId) {
            $res['seal_id'] = $this->sealId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ContractSignThirdSignerModel
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['tag'])){
            $model->tag = $map['tag'];
        }
        if(isset($map['sign_order'])){
            $model->signOrder = $map['sign_order'];
        }
        if(isset($map['org_name'])){
            $model->orgName = $map['org_name'];
        }
        if(isset($map['org_id_type'])){
            $model->orgIdType = $map['org_id_type'];
        }
        if(isset($map['org_id_number'])){
            $model->orgIdNumber = $map['org_id_number'];
        }
        if(isset($map['org_legal_name'])){
            $model->orgLegalName = $map['org_legal_name'];
        }
        if(isset($map['org_legal_id_number'])){
            $model->orgLegalIdNumber = $map['org_legal_id_number'];
        }
        if(isset($map['seal_id'])){
            $model->sealId = $map['seal_id'];
        }
        return $model;
    }
    // 三方机构签章位标签
    /**
     * @example bingfang
     * @var string
     */
    public $tag;

    // 落章顺序
    /**
     * @example 0
     * @var int
     */
    public $signOrder;

    // 三方机构名称
    /**
     * @example 测试三方企业
     * @var string
     */
    public $orgName;

    // 机构证件类型
    /**
     * @example CRED_ORG_USCC
     * @var string
     */
    public $orgIdType;

    // 三方机构证件号
    /**
     * @example 91301010101010101A
     * @var string
     */
    public $orgIdNumber;

    // 三方机构法人姓名
    /**
     * @example 李先生
     * @var string
     */
    public $orgLegalName;

    // 三方机构法人证件号
    /**
     * @example 91301010101010101A
     * @var string
     */
    public $orgLegalIdNumber;

    // 三方机构印章 ID
    /**
     * @example 21214212134123413413
     * @var string
     */
    public $sealId;

}
