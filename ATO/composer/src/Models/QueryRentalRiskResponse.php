<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class QueryRentalRiskResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'riskScore' => 'risk_score',
        'riskResult' => 'risk_result',
        'freeDepositAmount' => 'free_deposit_amount',
        'rejectReason' => 'reject_reason',
        'riskRank' => 'risk_rank',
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
        if (null !== $this->riskScore) {
            $res['risk_score'] = $this->riskScore;
        }
        if (null !== $this->riskResult) {
            $res['risk_result'] = $this->riskResult;
        }
        if (null !== $this->freeDepositAmount) {
            $res['free_deposit_amount'] = $this->freeDepositAmount;
        }
        if (null !== $this->rejectReason) {
            $res['reject_reason'] = $this->rejectReason;
        }
        if (null !== $this->riskRank) {
            $res['risk_rank'] = $this->riskRank;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryRentalRiskResponse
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
        if(isset($map['risk_score'])){
            $model->riskScore = $map['risk_score'];
        }
        if(isset($map['risk_result'])){
            $model->riskResult = $map['risk_result'];
        }
        if(isset($map['free_deposit_amount'])){
            $model->freeDepositAmount = $map['free_deposit_amount'];
        }
        if(isset($map['reject_reason'])){
            $model->rejectReason = $map['reject_reason'];
        }
        if(isset($map['risk_rank'])){
            $model->riskRank = $map['risk_rank'];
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

    // 原始评分（0-100）
    /**
     * @var string
     */
    public $riskScore;

    // 风控结果 PASS / REJECT
    /**
     * @var string
     */
    public $riskResult;

    // 免押额度（分），按商家策略计算
    /**
     * @var int
     */
    public $freeDepositAmount;

    // 拒绝原因，REJECT 时返回
    /**
     * @var string
     */
    public $rejectReason;

    // 风控区间
    /**
     * @var int
     */
    public $riskRank;

}
