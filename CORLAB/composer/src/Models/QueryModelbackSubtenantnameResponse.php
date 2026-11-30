<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CORLAB\Models;

use AlibabaCloud\Tea\Model;

class QueryModelbackSubtenantnameResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'channelTenant' => 'channel_tenant',
        'subTenantNames' => 'sub_tenant_names',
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
        if (null !== $this->channelTenant) {
            $res['channel_tenant'] = $this->channelTenant;
        }
        if (null !== $this->subTenantNames) {
            $res['sub_tenant_names'] = $this->subTenantNames;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryModelbackSubtenantnameResponse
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
        if(isset($map['channel_tenant'])){
            $model->channelTenant = $map['channel_tenant'];
        }
        if(isset($map['sub_tenant_names'])){
            if(!empty($map['sub_tenant_names'])){
                $model->subTenantNames = $map['sub_tenant_names'];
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

    // 用于判断是否为渠道租户，如果是渠道租户=true，如果是直客则返回false
    /**
     * @var string
     */
    public $channelTenant;

    // 返回的是该渠道租户下的二级租户信息
    /**
     * @var string[]
     */
    public $subTenantNames;

}
