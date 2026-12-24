<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

use AntChain\ATO\Models\SignCapabilityResult;
use AntChain\ATO\Models\SignActionInfo;

class RentalSignStatusResp extends Model {
    protected $_name = [
        'orderId' => 'order_id',
        'signNo' => 'sign_no',
        'signStatus' => 'sign_status',
        'depositType' => 'deposit_type',
        'depositAmount' => 'deposit_amount',
        'creditReduceAmount' => 'credit_reduce_amount',
        'preauthResult' => 'preauth_result',
        'withholdResult' => 'withhold_result',
        'contractResult' => 'contract_result',
        'actionAvailableList' => 'action_available_list',
        'unmetReason' => 'unmet_reason',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->orderId) {
            $res['order_id'] = $this->orderId;
        }
        if (null !== $this->signNo) {
            $res['sign_no'] = $this->signNo;
        }
        if (null !== $this->signStatus) {
            $res['sign_status'] = $this->signStatus;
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
        if (null !== $this->preauthResult) {
            $res['preauth_result'] = null !== $this->preauthResult ? $this->preauthResult->toMap() : null;
        }
        if (null !== $this->withholdResult) {
            $res['withhold_result'] = null !== $this->withholdResult ? $this->withholdResult->toMap() : null;
        }
        if (null !== $this->contractResult) {
            $res['contract_result'] = null !== $this->contractResult ? $this->contractResult->toMap() : null;
        }
        if (null !== $this->actionAvailableList) {
            $res['action_available_list'] = [];
            if(null !== $this->actionAvailableList && is_array($this->actionAvailableList)){
                $n = 0;
                foreach($this->actionAvailableList as $item){
                    $res['action_available_list'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        if (null !== $this->unmetReason) {
            $res['unmet_reason'] = $this->unmetReason;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return RentalSignStatusResp
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['order_id'])){
            $model->orderId = $map['order_id'];
        }
        if(isset($map['sign_no'])){
            $model->signNo = $map['sign_no'];
        }
        if(isset($map['sign_status'])){
            $model->signStatus = $map['sign_status'];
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
        if(isset($map['preauth_result'])){
            $model->preauthResult = SignCapabilityResult::fromMap($map['preauth_result']);
        }
        if(isset($map['withhold_result'])){
            $model->withholdResult = SignCapabilityResult::fromMap($map['withhold_result']);
        }
        if(isset($map['contract_result'])){
            $model->contractResult = SignCapabilityResult::fromMap($map['contract_result']);
        }
        if(isset($map['action_available_list'])){
            if(!empty($map['action_available_list'])){
                $model->actionAvailableList = [];
                $n = 0;
                foreach($map['action_available_list'] as $item) {
                    $model->actionAvailableList[$n++] = null !== $item ? SignActionInfo::fromMap($item) : $item;
                }
            }
        }
        if(isset($map['unmet_reason'])){
            $model->unmetReason = $map['unmet_reason'];
        }
        return $model;
    }
    // 订单号
    /**
     * @example 2026111200012345
     * @var string
     */
    public $orderId;

    // 签约单号
    /**
     * @example RS20261112000123
     * @var string
     */
    public $signNo;

    // 签约单状态
    /**
     * @example SIGNING
     * @var string
     */
    public $signStatus;

    // 押金方案
    /**
     * @example FREE_WITH_PREAUTH
     * @var string
     */
    public $depositType;

    // 商品押金（分）
    /**
     * @example 50000
     * @var int
     */
    public $depositAmount;

    // 信用减免金额（分）
    /**
     * @example 20000
     * @var int
     */
    public $creditReduceAmount;

    // 预授权冻结进度；方案不含预授权返回 status=NOT\_NEEDED
    /**
     * @example {}
     * @var SignCapabilityResult
     */
    public $preauthResult;

    // 代扣签约进度；方案不含代扣返回 status=NOT\_NEEDED。组合方案的代扣与预授权一并发起，二者各自独立收敛
    /**
     * @example {}
     * @var SignCapabilityResult
     */
    public $withholdResult;

    // 合同签署进度；方案不含合同返回 status=NOT\_NEEDED
    /**
     * @example {}
     * @var SignCapabilityResult
     */
    public $contractResult;

    // 当前仍有效、可拉起的参数列表，结构与发起签约返回的 actions 相同；无可用拉起参数时为空列表
    /**
     * @example [{}]
     * @var SignActionInfo[]
     */
    public $actionAvailableList;

    // 签约尚未完成的原因说明，由当前子结果与实时回查结果实时生成，不持久化；signStatus=SUCCESS 时为空
    /**
     * @example 原因说明
     * @var string
     */
    public $unmetReason;

}
