<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\INSURANCE_SAAS\Models;

use AlibabaCloud\Tea\Model;

class LifeLeadItem extends Model {
    protected $_name = [
        'leadId' => 'lead_id',
        'encryptedUserId' => 'encrypted_user_id',
        'taskId' => 'task_id',
        'extInfo' => 'ext_info',
    ];
    public function validate() {
        Model::validateRequired('leadId', $this->leadId, true);
        Model::validateRequired('encryptedUserId', $this->encryptedUserId, true);
        Model::validateRequired('taskId', $this->taskId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->leadId) {
            $res['lead_id'] = $this->leadId;
        }
        if (null !== $this->encryptedUserId) {
            $res['encrypted_user_id'] = $this->encryptedUserId;
        }
        if (null !== $this->taskId) {
            $res['task_id'] = $this->taskId;
        }
        if (null !== $this->extInfo) {
            $res['ext_info'] = $this->extInfo;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return LifeLeadItem
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['lead_id'])){
            $model->leadId = $map['lead_id'];
        }
        if(isset($map['encrypted_user_id'])){
            $model->encryptedUserId = $map['encrypted_user_id'];
        }
        if(isset($map['task_id'])){
            $model->taskId = $map['task_id'];
        }
        if(isset($map['ext_info'])){
            $model->extInfo = $map['ext_info'];
        }
        return $model;
    }
    // 统一线索ID，批内不可重复
    /**
     * @example 20261214xxxxxxxxxxx
     * @var string
     */
    public $leadId;

    // 加密后的用户标识
    /**
     * @example xxxx
     * @var string
     */
    public $encryptedUserId;

    // 外呼任务ID。蚂蚁据此映射「加V链路」
    /**
     * @example xxxx
     * @var string
     */
    public $taskId;

    // 单条扩展字段（JSON 字符串）
    /**
     * @example {}
     * @var string
     */
    public $extInfo;

}
