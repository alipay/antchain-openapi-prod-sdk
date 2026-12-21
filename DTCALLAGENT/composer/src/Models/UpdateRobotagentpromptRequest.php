<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\DTCALLAGENT\Models;

use AlibabaCloud\Tea\Model;

class UpdateRobotagentpromptRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'tenantId' => 'tenant_id',
        'instanceCode' => 'instance_code',
        'robotCode' => 'robot_code',
        'sysContentAgent' => 'sys_content_agent',
        'sensitiveWordRegex' => 'sensitive_word_regex',
        'sensitiveWordReply' => 'sensitive_word_reply',
        'openingContent' => 'opening_content',
        'voiceCode' => 'voice_code',
        'speechRate' => 'speech_rate',
    ];
    public function validate() {
        Model::validateRequired('tenantId', $this->tenantId, true);
        Model::validateRequired('instanceCode', $this->instanceCode, true);
        Model::validateRequired('robotCode', $this->robotCode, true);
        Model::validateRequired('sysContentAgent', $this->sysContentAgent, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->tenantId) {
            $res['tenant_id'] = $this->tenantId;
        }
        if (null !== $this->instanceCode) {
            $res['instance_code'] = $this->instanceCode;
        }
        if (null !== $this->robotCode) {
            $res['robot_code'] = $this->robotCode;
        }
        if (null !== $this->sysContentAgent) {
            $res['sys_content_agent'] = $this->sysContentAgent;
        }
        if (null !== $this->sensitiveWordRegex) {
            $res['sensitive_word_regex'] = $this->sensitiveWordRegex;
        }
        if (null !== $this->sensitiveWordReply) {
            $res['sensitive_word_reply'] = $this->sensitiveWordReply;
        }
        if (null !== $this->openingContent) {
            $res['opening_content'] = $this->openingContent;
        }
        if (null !== $this->voiceCode) {
            $res['voice_code'] = $this->voiceCode;
        }
        if (null !== $this->speechRate) {
            $res['speech_rate'] = $this->speechRate;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return UpdateRobotagentpromptRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['tenant_id'])){
            $model->tenantId = $map['tenant_id'];
        }
        if(isset($map['instance_code'])){
            $model->instanceCode = $map['instance_code'];
        }
        if(isset($map['robot_code'])){
            $model->robotCode = $map['robot_code'];
        }
        if(isset($map['sys_content_agent'])){
            $model->sysContentAgent = $map['sys_content_agent'];
        }
        if(isset($map['sensitive_word_regex'])){
            $model->sensitiveWordRegex = $map['sensitive_word_regex'];
        }
        if(isset($map['sensitive_word_reply'])){
            $model->sensitiveWordReply = $map['sensitive_word_reply'];
        }
        if(isset($map['opening_content'])){
            $model->openingContent = $map['opening_content'];
        }
        if(isset($map['voice_code'])){
            $model->voiceCode = $map['voice_code'];
        }
        if(isset($map['speech_rate'])){
            $model->speechRate = $map['speech_rate'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    // 租户id
    /**
     * @var string
     */
    public $tenantId;

    // 业务空间
    /**
     * @var string
     */
    public $instanceCode;

    // agentid
    /**
     * @var string
     */
    public $robotCode;

    // 提示词内容
    /**
     * @var string
     */
    public $sysContentAgent;

    // 敏感词定义
    /**
     * @var string
     */
    public $sensitiveWordRegex;

    // 敏感词回复
    /**
     * @var string
     */
    public $sensitiveWordReply;

    // 开常白
    /**
     * @var string
     */
    public $openingContent;

    // 音色
    /**
     * @var string
     */
    public $voiceCode;

    // 语速
    /**
     * @var int
     */
    public $speechRate;

}
