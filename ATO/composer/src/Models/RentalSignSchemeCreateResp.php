<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class RentalSignSchemeCreateResp extends Model {
    protected $_name = [
        'signNo' => 'sign_no',
        'signStatus' => 'sign_status',
        'depositType' => 'deposit_type',
        'creditReduceAmount' => 'credit_reduce_amount',
        'needPreauth' => 'need_preauth',
        'needWithhold' => 'need_withhold',
        'needContract' => 'need_contract',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->signNo) {
            $res['sign_no'] = $this->signNo;
        }
        if (null !== $this->signStatus) {
            $res['sign_status'] = $this->signStatus;
        }
        if (null !== $this->depositType) {
            $res['deposit_type'] = $this->depositType;
        }
        if (null !== $this->creditReduceAmount) {
            $res['credit_reduce_amount'] = $this->creditReduceAmount;
        }
        if (null !== $this->needPreauth) {
            $res['need_preauth'] = $this->needPreauth;
        }
        if (null !== $this->needWithhold) {
            $res['need_withhold'] = $this->needWithhold;
        }
        if (null !== $this->needContract) {
            $res['need_contract'] = $this->needContract;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return RentalSignSchemeCreateResp
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['sign_no'])){
            $model->signNo = $map['sign_no'];
        }
        if(isset($map['sign_status'])){
            $model->signStatus = $map['sign_status'];
        }
        if(isset($map['deposit_type'])){
            $model->depositType = $map['deposit_type'];
        }
        if(isset($map['credit_reduce_amount'])){
            $model->creditReduceAmount = $map['credit_reduce_amount'];
        }
        if(isset($map['need_preauth'])){
            $model->needPreauth = $map['need_preauth'];
        }
        if(isset($map['need_withhold'])){
            $model->needWithhold = $map['need_withhold'];
        }
        if(isset($map['need_contract'])){
            $model->needContract = $map['need_contract'];
        }
        return $model;
    }
    // 签约单号，供对账与排查；后续改方案、发起、查询均以 order_id 定位
    /**
     * @example RS20261112000123
     * @var string
     */
    public $signNo;

    // 签约单状态，见 SignStatusEnum；创建成功后为 INIT，重复建单回显当前实际状态
    /**
     * @example INIT
     * @var string
     */
    public $signStatus;

    // 落库的押金方案,DEPOSIT_FREE（仅免押）/ PREAUTH_ONLY（仅预授权）/ FREE_WITH_PREAUTH（免押&预授权）
    /**
     * @example DEPOSIT_FREE
     * @var string
     */
    public $depositType;

    // 落库的信用减免金额（分），供确认页与合同展示
    /**
     * @example 20000
     * @var int
     */
    public $creditReduceAmount;

    // 动作集：是否需要预授权冻结（INIT 阶段由改方案重算，发起后不可变）
    /**
     * @example true
     * @var bool
     */
    public $needPreauth;

    // 动作集：是否需要代扣签约（含信用减免的方案为 true）
    /**
     * @example true
     * @var bool
     */
    public $needWithhold;

    // 动作集：是否需要合同签署（由订单进件时的 contractEnabled 决定，不由本接口修改）
    /**
     * @example true
     * @var bool
     */
    public $needContract;

}
