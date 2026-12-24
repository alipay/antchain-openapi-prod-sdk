<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class RentalSignSchemeResp extends Model {
    protected $_name = [
        'depositType' => 'deposit_type',
        'creditReduceAmount' => 'credit_reduce_amount',
        'needPreauth' => 'need_preauth',
        'needWithhold' => 'need_withhold',
        'needContract' => 'need_contract',
        'returnUrl' => 'return_url',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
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
        if (null !== $this->returnUrl) {
            $res['return_url'] = $this->returnUrl;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return RentalSignSchemeResp
     */
    public static function fromMap($map = []) {
        $model = new self();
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
        if(isset($map['return_url'])){
            $model->returnUrl = $map['return_url'];
        }
        return $model;
    }
    // 修改后的押金方案，同入参
    /**
     * @example PREAUTH_ONLY
     * @var string
     */
    public $depositType;

    // 经校验落库的信用减免金额（分）
    /**
     * @example 0
     * @var int
     */
    public $creditReduceAmount;

    // 动作集：是否需要预授权冻结
    /**
     * @example true
     * @var bool
     */
    public $needPreauth;

    // 动作集：是否需要代扣签约（含信用减免的方案为 true；组合方案的代扣与预授权一并发起）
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

    // 合同签署完成后的回跳地址，用于小程序在合同签署完成后跳回；由订单快照的回跳配置生成，不经商家传入。本方案不含合同时为空
    /**
     * @example https://m.taobao.com/rental/confirm?orderId=2026111200012345
     * @var string
     */
    public $returnUrl;

}
