// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 手动签署区结构体
    public class ContractEHandSignFieldApplication : TeaModel {
        // 签署操作人个人账号标识，即操作本次签署的个人
        /// <summary>
        /// <b>Example:</b>
        /// <para>2c7de24aff3340f5b944ebac49545b8e</para>
        /// </summary>
        [NameInMap("account_id")]
        [Validation(Required=true)]
        public string AccountId { get; set; }

        // 签约主体账号标识，即本次签署对应任务的归属方，默认是签署操作人个人
        /// <summary>
        /// <b>Example:</b>
        /// <para>签署账号</para>
        /// </summary>
        [NameInMap("authorized_account_id")]
        [Validation(Required=false)]
        public string AuthorizedAccountId { get; set; }

        // 机构签约类别，当签约主体为机构时必传：2-机构盖章；
        /// <summary>
        /// <b>Example:</b>
        /// <para>2</para>
        /// </summary>
        [NameInMap("actor_indentity_type")]
        [Validation(Required=false)]
        public long? ActorIndentityType { get; set; }

        // 电子合同文件ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>fe7df2f477d649c18ebcfdfffeba253d</para>
        /// </summary>
        [NameInMap("file_id")]
        [Validation(Required=true)]
        public string FileId { get; set; }

        // 签署区顺序，默认1,且不小于1，顺序越小越先处理
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("order")]
        [Validation(Required=false)]
        public long? Order { get; set; }

        // 页码信息：当签署区signType为2时, 页码可以_-_分割, 例如1到15页，填"1-15"； 其他情况只能是数字；不指定xy坐标签署区可不填写
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("pos_page")]
        [Validation(Required=false)]
        public string PosPage { get; set; }

        // x坐标，页面签章必填，骑缝签章不填写
        /// <summary>
        /// <b>Example:</b>
        /// <para>1.1</para>
        /// </summary>
        [NameInMap("pos_x")]
        [Validation(Required=false)]
        public string PosX { get; set; }

        // y坐标
        /// <summary>
        /// <b>Example:</b>
        /// <para>1.1</para>
        /// </summary>
        [NameInMap("pos_y")]
        [Validation(Required=false)]
        public string PosY { get; set; }

        // 印章id
        /// <summary>
        /// <b>Example:</b>
        /// <para>bcd7ffd9-5caf-4342-bd1c-02257229ccd5</para>
        /// </summary>
        [NameInMap("seal_id")]
        [Validation(Required=false)]
        public string SealId { get; set; }

        // 是否需要添加签署日期，0-禁止 1-必须 ，默认0
        /// <summary>
        /// <b>Example:</b>
        /// <list type="bullet">
        /// <item><description></description></item>
        /// </list>
        /// </summary>
        [NameInMap("sign_date_bean_type")]
        [Validation(Required=false)]
        public long? SignDateBeanType { get; set; }

        // 签章日期字体大小,默认12
        /// <summary>
        /// <b>Example:</b>
        /// <list type="bullet">
        /// <item><description></description></item>
        /// </list>
        /// </summary>
        [NameInMap("sign_date_font_size")]
        [Validation(Required=false)]
        public long? SignDateFontSize { get; set; }

        // 签章日期格式，yyyy年MM月dd日
        /// <summary>
        /// <b>Example:</b>
        /// <para>yyyy年MM月dd日</para>
        /// </summary>
        [NameInMap("sign_date_format")]
        [Validation(Required=false)]
        public string SignDateFormat { get; set; }

        // 页码信息，当signDateBeanType为1时，代表签署的印章必须展示签署日期，默认放在印章正下方，签署人可拖拽日期到当前页面的其他位置，如果发起方指定签署位置的同时，需要同时指定日期盖章位置，则需传入日期盖章页码（与印章页码相同），在传入X\Y坐标即可。
        /// <summary>
        /// <b>Example:</b>
        /// <list type="bullet">
        /// <item><description></description></item>
        /// </list>
        /// </summary>
        [NameInMap("sign_date_pos_page")]
        [Validation(Required=false)]
        public long? SignDatePosPage { get; set; }

        // 签章日期x坐标，默认0
        /// <summary>
        /// <b>Example:</b>
        /// <para>1.1</para>
        /// </summary>
        [NameInMap("sign_date_pos_x")]
        [Validation(Required=false)]
        public string SignDatePosX { get; set; }

        // 签章日期y坐标，默认0
        /// <summary>
        /// <b>Example:</b>
        /// <para>1.1</para>
        /// </summary>
        [NameInMap("sign_date_pos_y")]
        [Validation(Required=false)]
        public string SignDatePosY { get; set; }

        // 签署类型，1-单页签署，2-骑缝签署，默认1
        /// <summary>
        /// <b>Example:</b>
        /// <list type="bullet">
        /// <item><description></description></item>
        /// </list>
        /// </summary>
        [NameInMap("sign_type")]
        [Validation(Required=false)]
        public long? SignType { get; set; }

        // 第三方业务流水号id，保证相同签署人、相同签约主体、相同签署顺序的任务，对应的第三方业务流水id唯一，默认空
        /// <summary>
        /// <b>Example:</b>
        /// <para>someordernumber</para>
        /// </summary>
        [NameInMap("third_order_no")]
        [Validation(Required=false)]
        public string ThirdOrderNo { get; set; }

        // 签署区宽，默认印章宽度
        /// <summary>
        /// <b>Example:</b>
        /// <para>100.0</para>
        /// </summary>
        [NameInMap("width")]
        [Validation(Required=false)]
        public string Width { get; set; }

        // 印章ids，只支持企业用户进行印章ID列表的设置；用于手动签署时，指定企业印章进行展示，实现手动选择印章进行签署。
        /// <summary>
        /// <b>Example:</b>
        /// <para>[&quot;印章id1&quot;,&quot;印章id2&quot;,....]</para>
        /// </summary>
        [NameInMap("seal_ids")]
        [Validation(Required=false)]
        public List<string> SealIds { get; set; }

        // 签署区预设xy坐标类型，0：不指定X/Y坐标 1：指定X/Y坐标 默认：指定X/Y坐标 ; 签署区设置时可以不指定XY坐标，签署方在签署时拖拽确定最终签署区域，支持在页面任何区域拖拽，个人和企业签署用印都支持
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("sign_field_type")]
        [Validation(Required=false)]
        public long? SignFieldType { get; set; }

        // 个人用户是否需要静默签署授权,默认false false-不需要,true-需要
        /// <summary>
        /// <b>Example:</b>
        /// <para>false</para>
        /// </summary>
        [NameInMap("agree_auto_sign")]
        [Validation(Required=false)]
        public bool? AgreeAutoSign { get; set; }

    }

}
