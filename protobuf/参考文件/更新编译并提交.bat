@echo off

%SVN安装路径%
set svn_path=C:\Program Files\TortoiseSVN\bin\TortoiseProc.exe

%proto路径%
set proto_path=../../../common/main/proto/

%提交路径%
set commit_path=../../../edit/main/amber_plan/Assets/_Resources/conf/proto

"%svn_path%" /command:update /path:%proto_path%  /closeonend:2
"%svn_path%" /command:update /path:%commit_path%  /closeonend:2

start /wait 开始编译.exe

"%svn_path%" /command:commit /path:%commit_path% /logmsg:"new pb"

echo "提交完成"