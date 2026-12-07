<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\RESOLVESERVICE\Models;

use AlibabaCloud\Tea\Model;

class QueryCustomerOutcallRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'customerAccount' => 'customer_account',
        'productType' => 'product_type',
        'phone' => 'phone',
        'relation' => 'relation',
        'freqCheck' => 'freq_check',
    ];
    public function validate() {
        Model::validateRequired('customerAccount', $this->customerAccount, true);
        Model::validateRequired('productType', $this->productType, true);
        Model::validateRequired('phone', $this->phone, true);
        Model::validateRequired('relation', $this->relation, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->customerAccount) {
            $res['customer_account'] = $this->customerAccount;
        }
        if (null !== $this->productType) {
            $res['product_type'] = $this->productType;
        }
        if (null !== $this->phone) {
            $res['phone'] = $this->phone;
        }
        if (null !== $this->relation) {
            $res['relation'] = $this->relation;
        }
        if (null !== $this->freqCheck) {
            $res['freq_check'] = $this->freqCheck;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryCustomerOutcallRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['customer_account'])){
            $model->customerAccount = $map['customer_account'];
        }
        if(isset($map['product_type'])){
            $model->productType = $map['product_type'];
        }
        if(isset($map['phone'])){
            $model->phone = $map['phone'];
        }
        if(isset($map['relation'])){
            $model->relation = $map['relation'];
        }
        if(isset($map['freq_check'])){
            $model->freqCheck = $map['freq_check'];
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

    // 客户号
    /**
     * @var string
     */
    public $customerAccount;

    // 产品类型
    /**
     * @var string
     */
    public $productType;

    // 本次计划拨打的手机号。多个号码时按号码逐个查询。
    /**
     * @var string
     */
    public $phone;

    // 拨打号码与客户的关系：1=本人，0=非本人（联系人/三方）。传其他值服务端按非本人处理
    /**
     * @var string
     */
    public $relation;

    // 本请求是否调用频次校验：默认 true（调用）；传 false 时本请求只查询逾期状态（原逻辑，不校验频次、不计数），不影响其他请求。频次校验实际生效需机构已在放开名单内（见 §5）
    /**
     * @var string
     */
    public $freqCheck;

}
