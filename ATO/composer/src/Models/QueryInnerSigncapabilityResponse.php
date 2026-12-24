<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

use AntChain\ATO\Models\SignCapabilityItem;
use AntChain\ATO\Models\SignCapabilityReason;

class QueryInnerSigncapabilityResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'configVersion' => 'config_version',
        'capabilities' => 'capabilities',
        'reasons' => 'reasons',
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
        if (null !== $this->configVersion) {
            $res['config_version'] = $this->configVersion;
        }
        if (null !== $this->capabilities) {
            $res['capabilities'] = [];
            if(null !== $this->capabilities && is_array($this->capabilities)){
                $n = 0;
                foreach($this->capabilities as $item){
                    $res['capabilities'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        if (null !== $this->reasons) {
            $res['reasons'] = [];
            if(null !== $this->reasons && is_array($this->reasons)){
                $n = 0;
                foreach($this->reasons as $item){
                    $res['reasons'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryInnerSigncapabilityResponse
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
        if(isset($map['config_version'])){
            $model->configVersion = $map['config_version'];
        }
        if(isset($map['capabilities'])){
            if(!empty($map['capabilities'])){
                $model->capabilities = [];
                $n = 0;
                foreach($map['capabilities'] as $item) {
                    $model->capabilities[$n++] = null !== $item ? SignCapabilityItem::fromMap($item) : $item;
                }
            }
        }
        if(isset($map['reasons'])){
            if(!empty($map['reasons'])){
                $model->reasons = [];
                $n = 0;
                foreach($map['reasons'] as $item) {
                    $model->reasons[$n++] = null !== $item ? SignCapabilityReason::fromMap($item) : $item;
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

    // 配置版本
    /**
     * @var string
     */
    public $configVersion;

    // 能力开关列表
    /**
     * @var SignCapabilityItem[]
     */
    public $capabilities;

    // 能力命中原因列表，仅排查用
    /**
     * @var SignCapabilityReason[]
     */
    public $reasons;

}
