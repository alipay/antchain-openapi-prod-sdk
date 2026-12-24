<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

use AntChain\ATO\Models\SignCapabilityResult;
use AntChain\ATO\Models\SignActionInfo;

class QuerySignSchemeResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'status' => 'status',
        'scene' => 'scene',
        'preauthResult' => 'preauth_result',
        'withholdResult' => 'withhold_result',
        'contractResult' => 'contract_result',
        'agreementNo' => 'agreement_no',
        'contractSignNo' => 'contract_sign_no',
        'depositType' => 'deposit_type',
        'depositAmount' => 'deposit_amount',
        'creditReduceAmount' => 'credit_reduce_amount',
        'preauthAmount' => 'preauth_amount',
        'preauthFrozenAmount' => 'preauth_frozen_amount',
        'signedOverdueMinutes' => 'signed_overdue_minutes',
        'actions' => 'actions',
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
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->scene) {
            $res['scene'] = $this->scene;
        }
        if (null !== $this->preauthResult) {
            $res['preauth_result'] = null !== $this->preauthResult ? $this->preauthResult->toMap() : null;
        }
        if (null !== $this->withholdResult) {
            $res['withhold_result'] = null !== $this->withholdResult ? $this->withholdResult->toMap() : null;
        }
        if (null !== $this->contractResult) {
            $res['contract_result'] = null !== $this->contractResult ? $this->contractResult->toMap() : null;
        }
        if (null !== $this->agreementNo) {
            $res['agreement_no'] = $this->agreementNo;
        }
        if (null !== $this->contractSignNo) {
            $res['contract_sign_no'] = $this->contractSignNo;
        }
        if (null !== $this->depositType) {
            $res['deposit_type'] = $this->depositType;
        }
        if (null !== $this->depositAmount) {
            $res['deposit_amount'] = $this->depositAmount;
        }
        if (null !== $this->creditReduceAmount) {
            $res['credit_reduce_amount'] = $this->creditReduceAmount;
        }
        if (null !== $this->preauthAmount) {
            $res['preauth_amount'] = $this->preauthAmount;
        }
        if (null !== $this->preauthFrozenAmount) {
            $res['preauth_frozen_amount'] = $this->preauthFrozenAmount;
        }
        if (null !== $this->signedOverdueMinutes) {
            $res['signed_overdue_minutes'] = $this->signedOverdueMinutes;
        }
        if (null !== $this->actions) {
            $res['actions'] = [];
            if(null !== $this->actions && is_array($this->actions)){
                $n = 0;
                foreach($this->actions as $item){
                    $res['actions'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QuerySignSchemeResponse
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
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['scene'])){
            $model->scene = $map['scene'];
        }
        if(isset($map['preauth_result'])){
            $model->preauthResult = SignCapabilityResult::fromMap($map['preauth_result']);
        }
        if(isset($map['withhold_result'])){
            $model->withholdResult = SignCapabilityResult::fromMap($map['withhold_result']);
        }
        if(isset($map['contract_result'])){
            $model->contractResult = SignCapabilityResult::fromMap($map['contract_result']);
        }
        if(isset($map['agreement_no'])){
            $model->agreementNo = $map['agreement_no'];
        }
        if(isset($map['contract_sign_no'])){
            $model->contractSignNo = $map['contract_sign_no'];
        }
        if(isset($map['deposit_type'])){
            $model->depositType = $map['deposit_type'];
        }
        if(isset($map['deposit_amount'])){
            $model->depositAmount = $map['deposit_amount'];
        }
        if(isset($map['credit_reduce_amount'])){
            $model->creditReduceAmount = $map['credit_reduce_amount'];
        }
        if(isset($map['preauth_amount'])){
            $model->preauthAmount = $map['preauth_amount'];
        }
        if(isset($map['preauth_frozen_amount'])){
            $model->preauthFrozenAmount = $map['preauth_frozen_amount'];
        }
        if(isset($map['signed_overdue_minutes'])){
            $model->signedOverdueMinutes = $map['signed_overdue_minutes'];
        }
        if(isset($map['actions'])){
            if(!empty($map['actions'])){
                $model->actions = [];
                $n = 0;
                foreach($map['actions'] as $item) {
                    $model->actions[$n++] = null !== $item ? SignActionInfo::fromMap($item) : $item;
                }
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

    // 签约单状态
    /**
     * @var string
     */
    public $status;

    // 签约场景： RENTAL（短租）
    /**
     * @var string
     */
    public $scene;

    // 预授权冻结进度；方案不含预授权返回 status=NOT_NEEDED
    /**
     * @var SignCapabilityResult
     */
    public $preauthResult;

    // 代扣签约进度；方案不含代扣返回 status=NOT\_NEEDED。组合方案的代扣与预授权一并发起，二者各自独立收敛
    /**
     * @var SignCapabilityResult
     */
    public $withholdResult;

    // 合同签署进度；方案不含合同返回 status=NOT\_NEEDED
    /**
     * @var SignCapabilityResult
     */
    public $contractResult;

    // 代扣协议号；方案不含代扣时为空
    /**
     * @var string
     */
    public $agreementNo;

    // 合同签署单号；方案不含合同时为空
    /**
     * @var string
     */
    public $contractSignNo;

    // 押金方案
    /**
     * @var string
     */
    public $depositType;

    // 商品押金（分）
    /**
     * @var int
     */
    public $depositAmount;

    // 信用减免金额（分）
    /**
     * @var int
     */
    public $creditReduceAmount;

    // 预授权申请冻结额（分），建单/改方案落库的申请额，不参与成功判定
    /**
     * @var int
     */
    public $preauthAmount;

    // 预授权实际冻结额（分），签约完成判定的资金依据；方案不含预授权或尚未冻结时为空
    /**
     * @var int
     */
    public $preauthFrozenAmount;

    // 签约后超期时长（分钟），建单/改方案落库值，签约完成时随订单域 signed 透传
    /**
     * @var int
     */
    public $signedOverdueMinutes;

    // 仍有效、已保存的拉起参数列表，结构与发起签约返回的 actions 相同；无可用拉起参数时为空列表
    /**
     * @var SignActionInfo[]
     */
    public $actions;

}
