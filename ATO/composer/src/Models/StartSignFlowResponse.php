<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

use AntChain\ATO\Models\SignActionInfo;

class StartSignFlowResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'status' => 'status',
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
     * @return StartSignFlowResponse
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

    // 受理后的签约单状态
    /**
     * @var string
     */
    public $status;

    // 本次受理返回的拉起参数列表，一个能力一条；空列表表示本次受理没有可返回的拉起参数（如重复受理）
    /**
     * @var SignActionInfo[]
     */
    public $actions;

}
