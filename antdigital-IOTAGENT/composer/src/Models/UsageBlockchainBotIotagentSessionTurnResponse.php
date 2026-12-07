<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

use AntChain\IOTAGENT\Models\TurnUsageTotal;
use AntChain\IOTAGENT\Models\TurnUsageModelCall;
use AntChain\IOTAGENT\Models\TurnUsageBillingItem;

class UsageBlockchainBotIotagentSessionTurnResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'sessionId' => 'session_id',
        'turnId' => 'turn_id',
        'settlementStatus' => 'settlement_status',
        'usageId' => 'usage_id',
        'complete' => 'complete',
        'turnDurationMs' => 'turn_duration_ms',
        'totalUsage' => 'total_usage',
        'modelCalls' => 'model_calls',
        'usageByBillingItem' => 'usage_by_billing_item',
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
        if (null !== $this->sessionId) {
            $res['session_id'] = $this->sessionId;
        }
        if (null !== $this->turnId) {
            $res['turn_id'] = $this->turnId;
        }
        if (null !== $this->settlementStatus) {
            $res['settlement_status'] = $this->settlementStatus;
        }
        if (null !== $this->usageId) {
            $res['usage_id'] = $this->usageId;
        }
        if (null !== $this->complete) {
            $res['complete'] = $this->complete;
        }
        if (null !== $this->turnDurationMs) {
            $res['turn_duration_ms'] = $this->turnDurationMs;
        }
        if (null !== $this->totalUsage) {
            $res['total_usage'] = null !== $this->totalUsage ? $this->totalUsage->toMap() : null;
        }
        if (null !== $this->modelCalls) {
            $res['model_calls'] = [];
            if(null !== $this->modelCalls && is_array($this->modelCalls)){
                $n = 0;
                foreach($this->modelCalls as $item){
                    $res['model_calls'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        if (null !== $this->usageByBillingItem) {
            $res['usage_by_billing_item'] = [];
            if(null !== $this->usageByBillingItem && is_array($this->usageByBillingItem)){
                $n = 0;
                foreach($this->usageByBillingItem as $item){
                    $res['usage_by_billing_item'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        return $res;
    }
    /**
     * @param array $map
     * @return UsageBlockchainBotIotagentSessionTurnResponse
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
        if(isset($map['session_id'])){
            $model->sessionId = $map['session_id'];
        }
        if(isset($map['turn_id'])){
            $model->turnId = $map['turn_id'];
        }
        if(isset($map['settlement_status'])){
            $model->settlementStatus = $map['settlement_status'];
        }
        if(isset($map['usage_id'])){
            $model->usageId = $map['usage_id'];
        }
        if(isset($map['complete'])){
            $model->complete = $map['complete'];
        }
        if(isset($map['turn_duration_ms'])){
            $model->turnDurationMs = $map['turn_duration_ms'];
        }
        if(isset($map['total_usage'])){
            $model->totalUsage = TurnUsageTotal::fromMap($map['total_usage']);
        }
        if(isset($map['model_calls'])){
            if(!empty($map['model_calls'])){
                $model->modelCalls = [];
                $n = 0;
                foreach($map['model_calls'] as $item) {
                    $model->modelCalls[$n++] = null !== $item ? TurnUsageModelCall::fromMap($item) : $item;
                }
            }
        }
        if(isset($map['usage_by_billing_item'])){
            if(!empty($map['usage_by_billing_item'])){
                $model->usageByBillingItem = [];
                $n = 0;
                foreach($map['usage_by_billing_item'] as $item) {
                    $model->usageByBillingItem[$n++] = null !== $item ? TurnUsageBillingItem::fromMap($item) : $item;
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

    // 会话ID
    /**
     * @var string
     */
    public $sessionId;

    // 轮次ID
    /**
     * @var string
     */
    public $turnId;

    // 结算状态：PENDING（运行中/等待输入/待核实，退避补查）或 FINAL
    /**
     * @var string
     */
    public $settlementStatus;

    // 结算凭证号，仅 FINAL 有值；与 Chat 收流帧一致，按此幂等落账
    /**
     * @var string
     */
    public $usageId;

    // 结算计量是否完整（不表示业务成功），仅 FINAL 有值
    /**
     * @var bool
     */
    public $complete;

    // Turn 开始至业务终态的墙钟耗时（毫秒），仅 FINAL 有值
    /**
     * @var int
     */
    public $turnDurationMs;

    // 整轮汇总，仅 FINAL 有值
    /**
     * @var TurnUsageTotal
     */
    public $totalUsage;

    // 逐次模型调用明细，仅 FINAL 有值
    /**
     * @var TurnUsageModelCall[]
     */
    public $modelCalls;

    // 按计费口径分组小计，仅存在不同计费口径时返回
    /**
     * @var TurnUsageBillingItem[]
     */
    public $usageByBillingItem;

}
