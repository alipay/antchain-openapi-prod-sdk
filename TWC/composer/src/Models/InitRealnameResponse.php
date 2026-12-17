<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class InitRealnameResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'flowId' => 'flow_id',
        'originalUrl' => 'original_url',
        'expire' => 'expire',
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
        if (null !== $this->flowId) {
            $res['flow_id'] = $this->flowId;
        }
        if (null !== $this->originalUrl) {
            $res['original_url'] = $this->originalUrl;
        }
        if (null !== $this->expire) {
            $res['expire'] = $this->expire;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return InitRealnameResponse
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
        if(isset($map['flow_id'])){
            $model->flowId = $map['flow_id'];
        }
        if(isset($map['original_url'])){
            $model->originalUrl = $map['original_url'];
        }
        if(isset($map['expire'])){
            $model->expire = $map['expire'];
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

    // 实名认证流程ID
    /**
     * @var string
     */
    public $flowId;

    // 支付宝刷脸链接，23小时内有效
    /**
     * @var string
     */
    public $originalUrl;

    // 链接失效时间，毫秒时间戳
    /**
     * @var int
     */
    public $expire;

}
