<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class ModifySignSchemeResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'depositType' => 'deposit_type',
        'creditReduceAmount' => 'credit_reduce_amount',
        'needPreauth' => 'need_preauth',
        'needWithhold' => 'need_withhold',
        'needContract' => 'need_contract',
        'agreementList' => 'agreement_list',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->reqMsgId) {
            $res['req_msg_id'] = $this->reqMsgId;
        }
        if (null !== $this->resultCode) {
            $res['result_code'] = $this->resultCode;
        }
        if (null !== $this->resultMsg) {
            $res['result_msg'] = $this->resultMsg;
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
        if (null !== $this->agreementList) {
            $res['agreement_list'] = $this->agreementList;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ModifySignSchemeResponse
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['req_msg_id'])){
            $model->reqMsgId = $map['req_msg_id'];
        }
        if(isset($map['result_code'])){
            $model->resultCode = $map['result_code'];
        }
        if(isset($map['result_msg'])){
            $model->resultMsg = $map['result_msg'];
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
        if(isset($map['agreement_list'])){
            if(!empty($map['agreement_list'])){
                $model->agreementList = $map['agreement_list'];
            }
        }
        return $model;
    }
    // 请求唯一ID，用于链路跟踪和问题排查
    /**
     * @var string
     */
    public $reqMsgId;

    // 结果码，一般OK表示调用成功
    /**
     * @var string
     */
    public $resultCode;

    // 异常信息的文本描述
    /**
     * @var string
     */
    public $resultMsg;

    // 押金方案
    /**
     * @var string
     */
    public $depositType;

    // 经校验落库的信用减免金额（分）
    /**
     * @var int
     */
    public $creditReduceAmount;

    // 动作集：是否需要预授权冻结
    /**
     * @var bool
     */
    public $needPreauth;

    // 动作集：是否需要代扣签约（含信用减免的方案为 true；组合方案的代扣与预授权一并发起）
    /**
     * @var bool
     */
    public $needWithhold;

    // 动作集：是否需要合同签署（由订单进件时的 contractEnabled 决定，不由本接口修改）
    /**
     * @var bool
     */
    public $needContract;

    // 协议清单，随免押/预授权参与与否变化
    /**
     * @var string[]
     */
    public $agreementList;

}
