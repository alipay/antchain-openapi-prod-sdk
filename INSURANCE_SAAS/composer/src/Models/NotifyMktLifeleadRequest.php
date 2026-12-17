<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\INSURANCE_SAAS\Models;

use AlibabaCloud\Tea\Model;

use AntChain\INSURANCE_SAAS\Models\LifeLeadItem;

class NotifyMktLifeleadRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'requestId' => 'request_id',
        'projectId' => 'project_id',
        'encryptionType' => 'encryption_type',
        'leadList' => 'lead_list',
        'extInfo' => 'ext_info',
    ];
    public function validate() {
        Model::validateRequired('requestId', $this->requestId, true);
        Model::validateRequired('projectId', $this->projectId, true);
        Model::validateRequired('encryptionType', $this->encryptionType, true);
        Model::validateRequired('leadList', $this->leadList, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->requestId) {
            $res['request_id'] = $this->requestId;
        }
        if (null !== $this->projectId) {
            $res['project_id'] = $this->projectId;
        }
        if (null !== $this->encryptionType) {
            $res['encryption_type'] = $this->encryptionType;
        }
        if (null !== $this->leadList) {
            $res['lead_list'] = [];
            if(null !== $this->leadList && is_array($this->leadList)){
                $n = 0;
                foreach($this->leadList as $item){
                    $res['lead_list'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        if (null !== $this->extInfo) {
            $res['ext_info'] = $this->extInfo;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return NotifyMktLifeleadRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['request_id'])){
            $model->requestId = $map['request_id'];
        }
        if(isset($map['project_id'])){
            $model->projectId = $map['project_id'];
        }
        if(isset($map['encryption_type'])){
            $model->encryptionType = $map['encryption_type'];
        }
        if(isset($map['lead_list'])){
            if(!empty($map['lead_list'])){
                $model->leadList = [];
                $n = 0;
                foreach($map['lead_list'] as $item) {
                    $model->leadList[$n++] = null !== $item ? LifeLeadItem::fromMap($item) : $item;
                }
            }
        }
        if(isset($map['ext_info'])){
            $model->extInfo = $map['ext_info'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    // 请求id
    /**
     * @var string
     */
    public $requestId;

    // 保险营销项目ID，由蚂蚁提供
    /**
     * @var string
     */
    public $projectId;

    // 加密类型：MD5 / SHA256 / MOBILE，整批一致
    /**
     * @var string
     */
    public $encryptionType;

    // 线索明细
    /**
     * @var LifeLeadItem[]
     */
    public $leadList;

    // 批次级扩展字段
    /**
     * @var string
     */
    public $extInfo;

}
