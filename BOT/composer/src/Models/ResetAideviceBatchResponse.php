<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\BOT\Models;

use AlibabaCloud\Tea\Model;

use AntChain\BOT\Models\AiDeviceResetResult;

class ResetAideviceBatchResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'deviceBatchResetResult' => 'device_batch_reset_result',
        'successDeviceList' => 'success_device_list',
        'failDeviceList' => 'fail_device_list',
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
        if (null !== $this->deviceBatchResetResult) {
            $res['device_batch_reset_result'] = [];
            if(null !== $this->deviceBatchResetResult && is_array($this->deviceBatchResetResult)){
                $n = 0;
                foreach($this->deviceBatchResetResult as $item){
                    $res['device_batch_reset_result'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        if (null !== $this->successDeviceList) {
            $res['success_device_list'] = $this->successDeviceList;
        }
        if (null !== $this->failDeviceList) {
            $res['fail_device_list'] = $this->failDeviceList;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ResetAideviceBatchResponse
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
        if(isset($map['device_batch_reset_result'])){
            if(!empty($map['device_batch_reset_result'])){
                $model->deviceBatchResetResult = [];
                $n = 0;
                foreach($map['device_batch_reset_result'] as $item) {
                    $model->deviceBatchResetResult[$n++] = null !== $item ? AiDeviceResetResult::fromMap($item) : $item;
                }
            }
        }
        if(isset($map['success_device_list'])){
            if(!empty($map['success_device_list'])){
                $model->successDeviceList = $map['success_device_list'];
            }
        }
        if(isset($map['fail_device_list'])){
            if(!empty($map['fail_device_list'])){
                $model->failDeviceList = $map['fail_device_list'];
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

    // 设备重置结果
    /**
     * @var AiDeviceResetResult[]
     */
    public $deviceBatchResetResult;

    // 成功的设备id
    /**
     * @var string[]
     */
    public $successDeviceList;

    // 失败的设备集合
    /**
     * @var string[]
     */
    public $failDeviceList;

}
